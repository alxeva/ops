package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
)

func insertIDTx(tx *sqlx.Tx, query string, args ...interface{}) (uint64, error) {
	return dbx.InsertID(tx, query, args...)
}

func idString(v uint64) string { return strconv.FormatUint(v, 10) }

// FindWebhookTokenByHash 按明文 Token 的哈希查找有效 Token。
func (r *Repository) FindWebhookTokenByHash(hash string) (entity.WebhookToken, error) {
	var tk entity.WebhookToken
	err := r.Get(&tk, "SELECT * FROM webhook_tokens WHERE token_hash = ? AND enabled = ? LIMIT 1", hash, true)
	return tk, err
}

// FindActiveWebhookToken 按项目 + 环境查找有效 Token。
func (r *Repository) FindActiveWebhookToken(projectID uint64, env string) (entity.WebhookToken, error) {
	var tk entity.WebhookToken
	err := r.Get(&tk, "SELECT * FROM webhook_tokens WHERE project_id = ? AND env_code = ? AND enabled = ? LIMIT 1",
		projectID, env, true)
	return tk, err
}

// FindProject 读取未删除项目。
func (r *Repository) FindProject(id uint64) (entity.Project, error) {
	var proj entity.Project
	err := r.Get(&proj, "SELECT * FROM projects WHERE id = ? AND deleted_at IS NULL", id)
	return proj, err
}

// FirstActiveAdmin 返回第一个可用管理员，作为无负责人项目的兜底处理人。
func (r *Repository) FirstActiveAdmin() (entity.User, error) {
	var admin entity.User
	err := r.Get(&admin, "SELECT * FROM sys_user WHERE role = ? AND status = ? AND deleted_at IS NULL ORDER BY id LIMIT 1",
		"admin", "active")
	return admin, err
}

// IncidentIDsByDedupe 批量取回已存在的建单，避免逐条告警查库。
func (r *Repository) IncidentIDsByDedupe(keys []string) map[string]uint64 {
	out := map[string]uint64{}
	if len(keys) == 0 {
		return out
	}
	query, args, err := sqlx.In("SELECT id, dedupe_key FROM incidents WHERE dedupe_key IN (?)", keys)
	if err != nil {
		return out
	}
	var found []struct {
		ID        uint64 `db:"id"`
		DedupeKey string `db:"dedupe_key"`
	}
	if r.Select(&found, query, args...) == nil {
		for _, f := range found {
			out[f.DedupeKey] = f.ID
		}
	}
	return out
}

// SLAResponseMinutes 读取等级对应的响应时限。
func (r *Repository) SLAResponseMinutes(level string) *int {
	var sla entity.SLAPolicy
	if err := r.Get(&sla, "SELECT * FROM sla_policies WHERE level = ? AND enabled = ? LIMIT 1", level, true); err != nil {
		return nil
	}
	v := sla.ResponseMinutes
	return &v
}

// CreateWebhookToken 使「项目 + 环境」旧 Token 失效并写入新 Token，事务内审计。
func (r *Repository) CreateWebhookToken(p principal.Principal, projectID uint64, env, prefix, tail, hash string, now time.Time) (uint64, error) {
	var id uint64
	err := r.TxX(context.Background(), func(tx *sqlx.Tx) error {
		if _, err := tx.Exec(tx.Rebind("UPDATE webhook_tokens SET enabled = ?, revoked_at = ? WHERE project_id = ? AND env_code = ?"),
			false, now, projectID, env); err != nil {
			return err
		}
		newID, err := insertIDTx(tx, `INSERT INTO webhook_tokens
			(project_id, env_code, token_prefix, token_tail, token_hash, enabled, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			projectID, env, prefix, tail, hash, true, p.UserID, now)
		if err != nil {
			return err
		}
		id = newID
		return r.AuditTx(tx, p, "webhook.token.generate", "webhook_token", idString(id),
			map[string]interface{}{"project_id": projectID, "env": env})
	})
	return id, err
}

// RevokeWebhookToken 失效指定 Token 并记录审计。
func (r *Repository) RevokeWebhookToken(p principal.Principal, id uint64, now time.Time) error {
	if _, err := r.Exec("UPDATE webhook_tokens SET enabled = ?, revoked_at = ? WHERE id = ?", false, now, id); err != nil {
		return err
	}
	return r.Audit(p, "webhook.token.revoke", "webhook_token", idString(id), nil)
}

// AlertIncidentInput 描述告警自动建单所需的字段。
type AlertIncidentInput struct {
	ProjectID   uint64
	EnvCode     string
	Title       string
	Level       string
	Category    string
	Scope       string
	Description string
	DedupeKey   string
	Name        string
	Instance    string
	Severity    string
	OwnerID     uint64
	OwnerIDs    string
	StartsAt    time.Time
	SLA         *int
}

// CreateAlertIncident 事务内生成编号、写入故障与时间线。
func (r *Repository) CreateAlertIncident(in AlertIncidentInput) (uint64, error) {
	var incidentID uint64
	err := r.TxX(context.Background(), func(tx *sqlx.Tx) error {
		now := time.Now()
		no, err := NextNoTx(tx, "incident", now.Format("20060102"), "INC", 2)
		if err != nil {
			return err
		}
		id, err := insertIDTx(tx, `INSERT INTO incidents
			(incident_no, title, level, category, scope, description, project_id, env_code, status,
			 reporter_id, owner_id, owner_ids, owner_manual, source, dedupe_key, alert_name, alert_instance, alert_severity,
			 resolution_reason, resolution_actions, resolution_root_cause, attribution,
			 reopen_count, alert_starts_at, sla_response_minutes, created_at, updated_at, version)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			no, in.Title, in.Level, in.Category, in.Scope, in.Description, in.ProjectID, in.EnvCode, "open",
			0, in.OwnerID, in.OwnerIDs, false, "webhook", in.DedupeKey, in.Name, in.Instance, in.Severity,
			"", "", "", "",
			0, in.StartsAt, in.SLA, now, now, 0)
		if err != nil {
			return err
		}
		incidentID = id
		_, err = tx.Exec(tx.Rebind(`INSERT INTO incident_timelines
			(incident_id, event_type, content, to_status, actor_name, created_at)
			VALUES (?, ?, ?, ?, ?, ?)`),
			incidentID, "create", "告警接入自动建单："+in.Name, "open", "告警系统", time.Now())
		return err
	})
	return incidentID, err
}

// WebhookLogInput 描述告警接入日志。
type WebhookLogInput struct {
	ProjectID  uint64
	EnvCode    string
	AlertName  string
	Instance   string
	Severity   string
	StartsAt   string
	Result     string
	IncidentID *uint64
	Payload    []byte
}

// WriteWebhookLog 写入告警接入日志（payload 截断到 4000 字节）。
func (r *Repository) WriteWebhookLog(in WebhookLogInput) {
	payload := in.Payload
	if len(payload) > 4000 {
		payload = payload[:4000]
	}
	_, _ = r.Exec(`INSERT INTO webhook_logs
		(project_id, env_code, alert_name, instance, severity, starts_at, result, incident_id, payload, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.ProjectID, in.EnvCode, in.AlertName, in.Instance, in.Severity, in.StartsAt, in.Result, in.IncidentID,
		string(payload), time.Now())
}
