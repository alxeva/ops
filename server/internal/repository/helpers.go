package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/pkg/principal"
)

var repoLog = logger.For("ops-server/repository")

// 本文件集中承载所有数据库访问的公共能力（查询、执行、审计、编号、字典、用户摘要）。
// service 层只调用这些方法，不再直接持有 SQL 与连接。

// Get / Select / Exec 统一处理占位符：调用方写 ?，其它方言由 Rebind 转换。
func (r *Repository) Get(dest interface{}, query string, args ...interface{}) error {
	err := r.DB.Get(dest, r.DB.Rebind(query), args...)
	if err != nil && !dbx.IsNoRows(err) {
		repoLog.Errorf("查询失败: %v | SQL: %s", err, dbx.CompactSQL(query))
	}
	return err
}

func (r *Repository) Select(dest interface{}, query string, args ...interface{}) error {
	err := r.DB.Select(dest, r.DB.Rebind(query), args...)
	if err != nil {
		repoLog.Errorf("查询失败: %v | SQL: %s", err, dbx.CompactSQL(query))
	}
	return err
}

func (r *Repository) Exec(query string, args ...interface{}) (sql.Result, error) {
	res, err := r.DB.Exec(r.DB.Rebind(query), args...)
	if err != nil {
		repoLog.Errorf("执行失败: %v | SQL: %s", err, dbx.CompactSQL(query))
	}
	return res, err
}

// InsertID 插入并返回自增主键。
func (r *Repository) InsertID(query string, args ...interface{}) (uint64, error) {
	return dbx.InsertID(r.DB, query, args...)
}

// ---------- 审计 ----------

func auditDetailRaw(detail interface{}) string {
	if detail == nil {
		return ""
	}
	if bs, err := json.Marshal(detail); err == nil {
		return string(bs)
	}
	return ""
}

// sqlExecer 同时被 *sqlx.DB 与 *sqlx.Tx 满足。
type sqlExecer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Rebind(query string) string
}

func auditWith(ex sqlExecer, p principal.Principal, action, objectType, objectID string, detail interface{}) error {
	var opID *uint64
	if p.UserID > 0 {
		opID = &p.UserID
	}
	_, err := ex.Exec(ex.Rebind(`INSERT INTO audit_log
		(trace_id, operator_id, operator_name, action, object_type, object_id, detail, ip, user_agent, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		dbx.NewID("tr"), opID, p.Name, action, objectType, objectID, auditDetailRaw(detail), "", "", time.Now())
	return err
}

// Audit 使用连接写审计（失败不阻断业务）。
func (r *Repository) Audit(p principal.Principal, action, objectType, objectID string, detail interface{}) error {
	return auditWith(r.DB, p, action, objectType, objectID, detail)
}

// AuditTx 使用事务写审计。
func (r *Repository) AuditTx(tx *sqlx.Tx, p principal.Principal, action, objectType, objectID string, detail interface{}) error {
	return auditWith(tx, p, action, objectType, objectID, detail)
}

// ---------- 业务编号 ----------

// NextNoTx 生成业务编号：PREFIX-期间-序号（事务内）。
// SELECT ... FOR UPDATE 对计数行加锁，避免并发事务读到同一序号导致单号重复。
func NextNoTx(tx *sqlx.Tx, bizType, period, prefix string, width int) (string, error) {
	const selForUpdate = "SELECT current_no FROM seq_counters WHERE biz_type = ? AND period = ? FOR UPDATE"
	var cur uint64
	err := tx.Get(&cur, tx.Rebind(selForUpdate), bizType, period)
	if dbx.IsNoRows(err) {
		cur = 1
		if _, err := tx.Exec(tx.Rebind("INSERT INTO seq_counters (biz_type, period, current_no) VALUES (?, ?, ?)"),
			bizType, period, cur); err != nil {
			// 并发首建同一期间：唯一键冲突后改为对已插入行加锁递增
			if !dbx.IsDuplicate(err) {
				return "", err
			}
			if err := tx.Get(&cur, tx.Rebind(selForUpdate), bizType, period); err != nil {
				return "", err
			}
			cur++
			if _, err := tx.Exec(tx.Rebind("UPDATE seq_counters SET current_no = ? WHERE biz_type = ? AND period = ?"),
				cur, bizType, period); err != nil {
				return "", err
			}
		}
	} else if err != nil {
		return "", err
	} else {
		cur++
		if _, err := tx.Exec(tx.Rebind("UPDATE seq_counters SET current_no = ? WHERE biz_type = ? AND period = ?"),
			cur, bizType, period); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%s-%s-%0*d", prefix, period, width, cur), nil
}

// ---------- 字典与基础数据 ----------

// DictItems 按类型读取字典项。
func (r *Repository) DictItems(dictType string) map[string]entity.DictItem {
	var dicts []entity.DictItem
	_ = r.Select(&dicts, "SELECT * FROM dict_items WHERE dict_type = ?", dictType)
	out := make(map[string]entity.DictItem, len(dicts))
	for _, d := range dicts {
		out[d.Code] = d
	}
	return out
}

// DictMap 返回字典编码到名称的映射。
func (r *Repository) DictMap(dictType string) map[string]string {
	out := map[string]string{}
	for code, d := range r.DictItems(dictType) {
		out[code] = d.Name
	}
	return out
}

// UserBriefs 按 ID 批量读取用户摘要（含班组名称）。
func (r *Repository) UserBriefs(ids ...uint64) map[uint64]dto.UserBrief {
	out := map[uint64]dto.UserBrief{}
	if len(ids) == 0 {
		return out
	}
	query, args, err := sqlx.In(`SELECT u.id, u.emp_no, u.name, u.role, u.team_id, COALESCE(t.name, '') AS team_name
		FROM sys_user u LEFT JOIN teams t ON t.id = u.team_id AND t.deleted_at IS NULL
		WHERE u.id IN (?) AND u.deleted_at IS NULL`, ids)
	if err != nil {
		return out
	}
	var rows []struct {
		ID       uint64  `db:"id"`
		EmpNo    string  `db:"emp_no"`
		Name     string  `db:"name"`
		Role     string  `db:"role"`
		TeamID   *uint64 `db:"team_id"`
		TeamName string  `db:"team_name"`
	}
	if err := r.Select(&rows, query, args...); err != nil {
		return out
	}
	for _, it := range rows {
		var tid uint64
		if it.TeamID != nil {
			tid = *it.TeamID
		}
		out[it.ID] = dto.UserBrief{ID: it.ID, EmpNo: it.EmpNo, Name: it.Name, Role: it.Role, TeamID: tid, Team: it.TeamName}
	}
	return out
}

func (r *Repository) AllUsers() []entity.User {
	var users []entity.User
	_ = r.Select(&users, "SELECT * FROM sys_user WHERE deleted_at IS NULL ORDER BY emp_no")
	return users
}

func (r *Repository) AllTeams() []entity.Team {
	var ts []entity.Team
	_ = r.Select(&ts, "SELECT * FROM teams WHERE deleted_at IS NULL")
	return ts
}

func (r *Repository) ShiftMap() map[uint64]entity.Shift {
	var shifts []entity.Shift
	_ = r.Select(&shifts, "SELECT * FROM shifts WHERE deleted_at IS NULL")
	out := make(map[uint64]entity.Shift, len(shifts))
	for _, s := range shifts {
		out[s.ID] = s
	}
	return out
}

func (r *Repository) ProjectMap() map[uint64]entity.Project {
	var ps []entity.Project
	_ = r.Select(&ps, "SELECT * FROM projects WHERE deleted_at IS NULL")
	out := make(map[uint64]entity.Project, len(ps))
	for _, p := range ps {
		out[p.ID] = p
	}
	return out
}
