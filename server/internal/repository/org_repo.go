package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// ---------- 人员 ----------

// CountUsersByEmpNo 统计同工号的未删除用户数。
func (r *Repository) CountUsersByEmpNo(empNo string) (int64, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM sys_user WHERE emp_no = ? AND deleted_at IS NULL", empNo)
	return n, err
}

// InsertUser 新建人员账号。
func (r *Repository) InsertUser(empNo, name string, email *string, phone, role string, teamID *uint64,
	passwordHash, status string, now time.Time) (uint64, error) {
	return r.InsertID(`INSERT INTO sys_user
		(emp_no, name, email, phone, role, team_id, password_hash, status, login_fail_cnt, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		empNo, name, email, phone, role, teamID, passwordHash, status, 0, 0, now, now)
}

// UpdateUser 按白名单字段更新人员信息。
func (r *Repository) UpdateUser(id uint64, fields map[string]interface{}) error {
	set, args := dbx.BuildSet(fields)
	args = append(args, id)
	_, err := r.Exec("UPDATE sys_user SET "+set+" WHERE id = ? AND deleted_at IS NULL", args...)
	return err
}

// SetUserStatus 更新账号状态。
func (r *Repository) SetUserStatus(id uint64, status string, now time.Time) error {
	_, err := r.Exec("UPDATE sys_user SET status = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		status, now, id)
	return err
}

// SetUserPassword 重置账号密码。
func (r *Repository) SetUserPassword(id uint64, hash string, now time.Time) error {
	_, err := r.Exec("UPDATE sys_user SET password_hash = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		hash, now, id)
	return err
}

// CountOpenTasks 统计人员名下未完成任务数。
func (r *Repository) CountOpenTasks(userID uint64) (int64, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND status IN (?, ?)", userID, "todo", "doing")
	return n, err
}

// CountOpenIncidents 统计人员名下未闭合故障数。
func (r *Repository) CountOpenIncidents(userID uint64) (int64, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM incidents WHERE owner_id = ? AND status <> ?", userID, "closed")
	return n, err
}

// CountUsersInTeam 统计班组下的未删除人员数。
func (r *Repository) CountUsersInTeam(teamID uint64) (int64, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM sys_user WHERE team_id = ? AND deleted_at IS NULL", teamID)
	return n, err
}

// ---------- 班组 ----------

// TeamName 读取班组名称，不存在或已删除时返回空串。
func (r *Repository) TeamName(id uint64) string {
	var name string
	if r.Get(&name, "SELECT name FROM teams WHERE id = ? AND deleted_at IS NULL", id) != nil {
		return ""
	}
	return name
}

func (r *Repository) InsertTeam(name, desc string, now time.Time) (uint64, error) {
	return r.InsertID("INSERT INTO teams (name, description, created_at, updated_at) VALUES (?, ?, ?, ?)",
		name, desc, now, now)
}

func (r *Repository) UpdateTeam(id uint64, name, desc string, now time.Time) error {
	_, err := r.Exec("UPDATE teams SET name = ?, description = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		name, desc, now, id)
	return err
}

func (r *Repository) SoftDeleteTeam(id uint64, now time.Time) error {
	_, err := r.Exec("UPDATE teams SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", now, id)
	return err
}

// ---------- 班次 ----------

func (r *Repository) InsertShift(name, startTime, endTime, color string, now time.Time) (uint64, error) {
	return r.InsertID(`INSERT INTO shifts (name, start_time, end_time, color, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, name, startTime, endTime, color, now, now)
}

func (r *Repository) UpdateShift(id uint64, name, startTime, endTime, color string, now time.Time) error {
	_, err := r.Exec(`UPDATE shifts SET name = ?, start_time = ?, end_time = ?, color = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`, name, startTime, endTime, color, now, id)
	return err
}

func (r *Repository) SoftDeleteShift(id uint64, now time.Time) error {
	_, err := r.Exec("UPDATE shifts SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", now, id)
	return err
}

// CountShiftPlans 统计引用班次的排班计划数。
func (r *Repository) CountShiftPlans(shiftID uint64) (int64, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM schedule_plans WHERE shift_id = ? AND deleted_at IS NULL", shiftID)
	return n, err
}

// CountShiftEntries 统计引用班次的当班记录数。
func (r *Repository) CountShiftEntries(shiftID uint64) (int64, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM schedule_entries WHERE shift_id = ?", shiftID)
	return n, err
}

// ---------- 字典 ----------

func (r *Repository) InsertDictItem(dictType, code, name, remark, extra string, sortNo int, enabled bool,
	now time.Time) (uint64, error) {
	return r.InsertID(`INSERT INTO dict_items
		(dict_type, code, name, remark, extra, sort_no, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		dictType, code, name, remark, extra, sortNo, enabled, now, now)
}

func (r *Repository) UpdateDictItem(id uint64, name, remark, extra string, sortNo int, enabled bool,
	now time.Time) error {
	_, err := r.Exec(`UPDATE dict_items SET name = ?, remark = ?, extra = ?, sort_no = ?, enabled = ?, updated_at = ?
		WHERE id = ?`, name, remark, extra, sortNo, enabled, now, id)
	return err
}

func (r *Repository) DeleteDictItem(id uint64) error {
	_, err := r.Exec("DELETE FROM dict_items WHERE id = ?", id)
	return err
}

// FindDictItem 读取单个字典项。
func (r *Repository) FindDictItem(id uint64) (entity.DictItem, error) {
	var d entity.DictItem
	err := r.Get(&d, "SELECT * FROM dict_items WHERE id = ?", id)
	return d, err
}

// CountProjectEnvsByCode 统计环境编码被项目引用的次数（读取 projects.env_codes）。
func (r *Repository) CountProjectEnvsByCode(envCode string) (int64, error) {
	var raws []string
	if err := r.Select(&raws, "SELECT env_codes FROM projects WHERE deleted_at IS NULL"); err != nil {
		return 0, err
	}
	var n int64
	for _, raw := range raws {
		var codes entity.CodeList
		if err := codes.Scan(raw); err != nil {
			continue
		}
		if codes.Contains(envCode) {
			n++
		}
	}
	return n, nil
}

// ---------- SLA / KPI ----------

// UpdateSLAPolicyTx 事务内更新单条 SLA 策略。
func (r *Repository) UpdateSLAPolicyTx(tx *sqlx.Tx, it entity.SLAPolicy, userID uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE sla_policies
		SET response_minutes = ?, resolve_minutes = ?, enabled = ?, updated_by = ?, updated_at = ?
		WHERE level = ?`),
		it.ResponseMinutes, it.ResolveMinutes, it.Enabled, userID, now, it.Level)
	return err
}

// GetKPIWeight 读取 KPI 权重配置（取最新一条）。
func (r *Repository) GetKPIWeight() (entity.KPIWeight, error) {
	var w entity.KPIWeight
	err := r.Get(&w, "SELECT * FROM kpi_weights ORDER BY id LIMIT 1")
	return w, err
}

func (r *Repository) InsertKPIWeight(in entity.KPIWeight, userID uint64, now time.Time) (uint64, error) {
	return r.InsertID(`INSERT INTO kpi_weights
		(task_rate, miss_rate, response_rate, improvement_rate, attendance_rate, bonus_weight, updated_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.TaskRate, in.MissRate, in.ResponseRate, in.ImprovementRate, in.AttendanceRate, in.BonusWeight, userID, now, now)
}

func (r *Repository) UpdateKPIWeight(id uint64, in entity.KPIWeight, userID uint64, now time.Time) error {
	_, err := r.Exec(`UPDATE kpi_weights SET task_rate = ?, miss_rate = ?, response_rate = ?,
		improvement_rate = ?, attendance_rate = ?, bonus_weight = ?, updated_by = ?, updated_at = ? WHERE id = ?`,
		in.TaskRate, in.MissRate, in.ResponseRate, in.ImprovementRate, in.AttendanceRate, in.BonusWeight, userID, now, id)
	return err
}
