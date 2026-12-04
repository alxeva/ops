package query

import (
	"encoding/json"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
)

// ListHandovers 读取最近 100 条交接记录，含双方人员信息。
func (q *Queries) ListHandovers() []dto.HandoverRow {
	var rows []struct {
		entity.Handover
		FromUID      uint64  `db:"from_uid"`
		FromEmpNo    string  `db:"from_emp_no"`
		FromName     string  `db:"from_name"`
		FromRole     string  `db:"from_role"`
		FromTeamID   *uint64 `db:"from_team_id"`
		FromTeamName string  `db:"from_team_name"`
		ToUID        uint64  `db:"to_uid"`
		ToEmpNo      string  `db:"to_emp_no"`
		ToName       string  `db:"to_name"`
		ToRole       string  `db:"to_role"`
		ToTeamID     *uint64 `db:"to_team_id"`
		ToTeamName   string  `db:"to_team_name"`
	}
	_ = q.selectx(&rows, `SELECT h.*,
			COALESCE(fu.id, 0) AS from_uid,
			COALESCE(fu.emp_no, '') AS from_emp_no,
			COALESCE(fu.name, '') AS from_name,
			COALESCE(fu.role, '') AS from_role,
			fu.team_id AS from_team_id,
			COALESCE(ft.name, '') AS from_team_name,
			COALESCE(tu.id, 0) AS to_uid,
			COALESCE(tu.emp_no, '') AS to_emp_no,
			COALESCE(tu.name, '') AS to_name,
			COALESCE(tu.role, '') AS to_role,
			tu.team_id AS to_team_id,
			COALESCE(tt.name, '') AS to_team_name
		FROM handovers h
		LEFT JOIN sys_user fu ON fu.id = h.from_user_id AND fu.deleted_at IS NULL
		LEFT JOIN teams ft ON ft.id = fu.team_id AND ft.deleted_at IS NULL
		LEFT JOIN sys_user tu ON tu.id = h.to_user_id AND tu.deleted_at IS NULL
		LEFT JOIN teams tt ON tt.id = tu.team_id AND tt.deleted_at IS NULL
		ORDER BY h.id DESC LIMIT 100`)
	out := make([]dto.HandoverRow, 0, len(rows))
	for _, it := range rows {
		var stat dto.HandoverStat
		_ = json.Unmarshal([]byte(it.StatJSON), &stat)
		var fromTeamID, toTeamID uint64
		if it.FromTeamID != nil {
			fromTeamID = *it.FromTeamID
		}
		if it.ToTeamID != nil {
			toTeamID = *it.ToTeamID
		}
		out = append(out, dto.HandoverRow{ID: it.ID, HandoverNo: it.HandoverNo,
			FromUser: dto.UserBrief{ID: it.FromUID, EmpNo: it.FromEmpNo, Name: it.FromName,
				Role: it.FromRole, TeamID: fromTeamID, Team: it.FromTeamName},
			ToUser: dto.UserBrief{ID: it.ToUID, EmpNo: it.ToEmpNo, Name: it.ToName,
				Role: it.ToRole, TeamID: toTeamID, Team: it.ToTeamName},
			Type: it.HandoverType, EffectiveDate: it.EffectiveDate, Stat: stat,
			Description: it.Description, DisabledFrom: it.DisabledFrom, CreatedAt: it.CreatedAt})
	}
	return out
}

// HandoverPreview 统计指定人员在选定范围内的待交接数量。
func (q *Queries) HandoverPreview(fromUserID uint64, scopes []string) dto.HandoverPreview {
	pv := dto.HandoverPreview{}
	scopeSet := map[string]bool{}
	for _, sc := range scopes {
		scopeSet[sc] = true
	}
	if scopeSet["task"] {
		if sqlText, args, err := sqlx.In("SELECT COUNT(*) FROM tasks WHERE assignee_id = ? AND status IN (?)",
			fromUserID, []string{"todo", "doing"}); err == nil {
			_ = q.getx(&pv.Tasks, sqlText, args...)
		}
	}
	if scopeSet["incident"] {
		_ = q.getx(&pv.Incidents, "SELECT COUNT(*) FROM incidents WHERE owner_id = ? AND status <> ?",
			fromUserID, "closed")
	}
	if scopeSet["project"] {
		_ = q.getx(&pv.Projects, "SELECT COUNT(*) FROM projects WHERE owner_id = ? AND status <> ? AND deleted_at IS NULL",
			fromUserID, "done")
	}
	if scopeSet["schedule"] {
		if plans, err := q.Repo.EnabledPlans(); err == nil {
			for _, pl := range plans {
				for _, id := range pl.MemberIDs() {
					if id == fromUserID {
						pv.Plans++
						break
					}
				}
			}
		}
	}
	if scopeSet["improvement"] {
		if sqlText, args, err := sqlx.In(`SELECT COUNT(*) FROM improvements
			WHERE (submitted_by = ? OR owner_id = ?) AND status NOT IN (?) AND deleted_at IS NULL`,
			fromUserID, fromUserID, []string{"closed", "rejected"}); err == nil {
			_ = q.getx(&pv.Improvements, sqlText, args...)
		}
	}
	pv.Total = pv.Tasks + pv.Incidents + pv.Projects + pv.Plans + pv.Improvements
	return pv
}
