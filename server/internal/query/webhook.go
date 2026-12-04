package query

import (
	"time"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
)

// ListWebhookTokens 返回告警接入 Token 列表（脱敏）。
func (q *Queries) ListWebhookTokens() []dto.WebhookTokenRow {
	var rows []struct {
		ID            uint64     `db:"id"`
		ProjectID     uint64     `db:"project_id"`
		ProjectName   string     `db:"project_name"`
		EnvCode       string     `db:"env_code"`
		TokenPrefix   string     `db:"token_prefix"`
		TokenTail     string     `db:"token_tail"`
		Enabled       bool       `db:"enabled"`
		CreatedAt     time.Time  `db:"created_at"`
		CreatedByName string     `db:"created_by_name"`
		RevokedAt     *time.Time `db:"revoked_at"`
	}
	_ = q.selectx(&rows, `SELECT t.id, t.project_id, COALESCE(p.name, '') AS project_name, t.env_code,
			t.token_prefix, t.token_tail, t.enabled, t.created_at,
			COALESCE(u.name, '') AS created_by_name, t.revoked_at
		FROM webhook_tokens t
		LEFT JOIN projects p ON p.id = t.project_id AND p.deleted_at IS NULL
		LEFT JOIN sys_user u ON u.id = t.created_by AND u.deleted_at IS NULL
		ORDER BY t.id DESC`)
	out := make([]dto.WebhookTokenRow, 0, len(rows))
	for _, t := range rows {
		out = append(out, dto.WebhookTokenRow{ID: t.ID, ProjectID: t.ProjectID, ProjectName: t.ProjectName,
			EnvCode: t.EnvCode, Masked: t.TokenPrefix + "****" + t.TokenTail, Enabled: t.Enabled,
			CreatedAt: t.CreatedAt, CreatedByName: t.CreatedByName, RevokedAt: t.RevokedAt})
	}
	return out
}

// WebhookLogs 返回告警接入日志的分页数据与总数。
func (q *Queries) WebhookLogs(page, size int, result string) ([]dto.WebhookLogRow, int64) {
	var c conds
	if result != "" {
		c.add("l.result = ?", result)
	}
	where := c.where()
	var total int64
	_ = q.getx(&total, "SELECT COUNT(*) FROM webhook_logs l"+where, c.values()...)
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	var rows []struct {
		entity.WebhookLog
		ProjectName string `db:"project_name"`
	}
	args := append(append([]interface{}{}, c.values()...), size, (page-1)*size)
	_ = q.selectx(&rows, `SELECT l.*, COALESCE(p.name, '') AS project_name
		FROM webhook_logs l LEFT JOIN projects p ON p.id = l.project_id AND p.deleted_at IS NULL`+
		where+" ORDER BY l.id DESC LIMIT ? OFFSET ?", args...)
	out := make([]dto.WebhookLogRow, 0, len(rows))
	for _, l := range rows {
		row := dto.WebhookLogRow{ID: l.ID, EnvCode: l.EnvCode, AlertName: l.AlertName, Instance: l.Instance,
			Severity: l.Severity, StartsAt: l.StartsAt, Result: l.Result, IncidentID: l.IncidentID,
			CreatedAt: l.CreatedAt, ProjectName: l.ProjectName}
		if l.ProjectID != nil {
			row.ProjectID = *l.ProjectID
		}
		out = append(out, row)
	}
	return out, total
}
