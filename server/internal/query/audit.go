package query

import (
	"time"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
)

// ListAudit 读取审计日志：一次查询同时取当页数据、筛选后总数与今日数量。
func (q *Queries) ListAudit(in dto.AuditQuery) ([]dto.AuditRow, int64, int64) {
	var c conds
	if in.OperatorName != "" {
		c.add("operator_name LIKE ?", "%"+in.OperatorName+"%")
	}
	if in.Action != "" {
		c.add("action LIKE ?", in.Action+"%")
	}
	if in.ObjectType != "" {
		c.add("object_type = ?", in.ObjectType)
	}
	if in.DateFrom != "" {
		c.add("created_at >= ?", in.DateFrom+" 00:00:00")
	}
	if in.DateTo != "" {
		c.add("created_at <= ?", in.DateTo+" 23:59:59")
	}
	if in.Keyword != "" {
		c.add("(detail LIKE ? OR object_id LIKE ?)", "%"+in.Keyword+"%", "%"+in.Keyword+"%")
	}
	where := c.where()

	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 20
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	const todayExpr = "COALESCE(SUM(CASE WHEN created_at >= ? THEN 1 ELSE 0 END) OVER(), 0) AS today_count"

	var rows []struct {
		entity.AuditLog
		TotalCount int64 `db:"total_count"`
		TodayCount int64 `db:"today_count"`
	}
	args := make([]interface{}, 0, len(c.values())+3)
	args = append(args, todayStart)
	args = append(args, c.values()...)
	args = append(args, in.Size, (in.Page-1)*in.Size)
	_ = q.selectx(&rows,
		"SELECT id, trace_id, operator_id, operator_name, action, object_type, object_id, detail, ip, user_agent, created_at, "+
			"COUNT(*) OVER() AS total_count, "+todayExpr+
			" FROM audit_log"+where+" ORDER BY id DESC LIMIT ? OFFSET ?", args...)

	var total, today int64
	if len(rows) > 0 {
		total = rows[0].TotalCount
		today = rows[0].TodayCount
	} else {
		// 空结果没有可读取的窗口列，回退一次聚合查询。
		var fb struct {
			Total int64 `db:"total"`
			Today int64 `db:"today"`
		}
		fbArgs := append([]interface{}{todayStart}, c.values()...)
		_ = q.getx(&fb, "SELECT COUNT(*) AS total, "+
			"COALESCE(SUM(CASE WHEN created_at >= ? THEN 1 ELSE 0 END), 0) AS today FROM audit_log"+where, fbArgs...)
		total, today = fb.Total, fb.Today
	}

	out := make([]dto.AuditRow, 0, len(rows))
	for _, l := range rows {
		out = append(out, dto.AuditRow{ID: l.ID, TraceID: l.TraceID, OperatorID: l.OperatorID,
			OperatorName: l.OperatorName, Action: l.Action, ObjectType: l.ObjectType, ObjectID: l.ObjectID,
			Detail: l.Detail, CreatedAt: l.CreatedAt})
	}
	return out, total, today
}
