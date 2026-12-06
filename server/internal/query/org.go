package query

import (
	"time"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
)

// ListUsers 读取人员列表：人员与班组一条 JOIN 取回，避免逐行查班组名。
func (q *Queries) ListUsers(keyword, role, status string, teamID uint64) []dto.UserRow {
	var c conds
	c.add("u.deleted_at IS NULL")
	if keyword != "" {
		like := "%" + keyword + "%"
		c.add("(u.emp_no LIKE ? OR u.name LIKE ? OR u.email LIKE ?)", like, like, like)
	}
	if role != "" {
		c.add("u.role = ?", role)
	}
	if status != "" {
		c.add("u.status = ?", status)
	}
	if teamID > 0 {
		c.add("u.team_id = ?", teamID)
	}
	var rows []struct {
		ID          uint64
		EmpNo       string
		Name        string
		Email       *string
		Phone       string
		Role        string
		Status      string
		TeamID      *uint64
		TeamName    *string
		LastLoginAt *time.Time
	}
	_ = q.selectx(&rows, `SELECT u.id, u.emp_no, u.name, u.email, u.phone, u.role, u.status,
			u.team_id, t.name AS team_name, u.last_login_at
		FROM sys_user u
		LEFT JOIN teams t ON t.id = u.team_id AND t.deleted_at IS NULL`+c.where()+`
		ORDER BY u.emp_no`, c.values()...)
	out := make([]dto.UserRow, 0, len(rows))
	for _, u := range rows {
		row := dto.UserRow{ID: u.ID, EmpNo: u.EmpNo, Name: u.Name, Phone: u.Phone, Role: u.Role,
			Status: u.Status, LastLoginAt: u.LastLoginAt}
		if u.Email != nil {
			row.Email = *u.Email
		}
		if u.TeamID != nil {
			row.TeamID = *u.TeamID
		}
		if u.TeamName != nil {
			row.TeamName = *u.TeamName
			row.Team = *u.TeamName
		}
		out = append(out, row)
	}
	return out
}

// ListTeams 读取全部未删除班组。
func (q *Queries) ListTeams() []entity.Team {
	var out []entity.Team
	_ = q.selectx(&out, "SELECT * FROM teams WHERE deleted_at IS NULL")
	return out
}

// ListShifts 读取全部未删除班次。
func (q *Queries) ListShifts() []entity.Shift {
	var out []entity.Shift
	_ = q.selectx(&out, "SELECT * FROM shifts WHERE deleted_at IS NULL ORDER BY start_time")
	return out
}

// ListDicts 读取字典项；withUsage 为 true 时附带业务引用次数（管理端使用）。
func (q *Queries) ListDicts(dictType string, withUsage bool) []entity.DictItem {
	var out []entity.DictItem
	sqlText := "SELECT d.*"
	if withUsage {
		// 别名避开 MySQL 保留字 usage，同时兼容 PostgreSQL 的反引号语法差异
		sqlText += ", " + dictUsageExpr() + " AS usage_count"
	}
	sqlText += " FROM dict_items d"
	if withUsage {
		sqlText += dictUsageJoins()
	}
	if dictType != "" {
		sqlText += " WHERE d.dict_type = ?"
	}
	sqlText += " ORDER BY d.dict_type, d.sort_no"
	if dictType != "" {
		_ = q.selectx(&out, sqlText, dictType)
	} else {
		_ = q.selectx(&out, sqlText)
	}
	return out
}

// dictUsageExpr 汇总各业务表的引用次数。
func dictUsageExpr() string {
	return "COALESCE(c.n, 0) + COALESCE(a.n, 0) + COALESCE(e.n, 0)"
}

// dictUsageJoins 按字典类型关联业务数据，统计字典项被引用的次数，一次 SQL 取回。
func dictUsageJoins() string {
	return `
	LEFT JOIN (SELECT category AS k, COUNT(*) AS n FROM incidents GROUP BY category) c
		ON d.dict_type = 'incident_category' AND c.k = d.code
	LEFT JOIN (SELECT attribution AS k, COUNT(*) AS n FROM incidents WHERE attribution <> '' GROUP BY attribution) a
		ON d.dict_type = 'attribution' AND a.k = d.code
	LEFT JOIN (SELECT k, COUNT(*) AS n FROM (
		SELECT env_code AS k FROM tasks
		UNION ALL
		SELECT env_code AS k FROM incidents
	) x GROUP BY k) e
		ON d.dict_type = 'environment' AND e.k = d.code`
}

// DictTypes 读取全部字典类型。
func (q *Queries) DictTypes() []string {
	var out []string
	_ = q.selectx(&out, "SELECT DISTINCT dict_type FROM dict_items ORDER BY dict_type")
	return out
}

// ListSLA 读取 SLA 策略。
func (q *Queries) ListSLA() []entity.SLAPolicy {
	var out []entity.SLAPolicy
	_ = q.selectx(&out, "SELECT * FROM sla_policies ORDER BY level")
	return out
}

// GetKPIWeight 读取 KPI 权重配置（取最新一条）。
func (q *Queries) GetKPIWeight() (entity.KPIWeight, error) {
	var w entity.KPIWeight
	err := q.getx(&w, "SELECT * FROM kpi_weights ORDER BY id LIMIT 1")
	return w, err
}
