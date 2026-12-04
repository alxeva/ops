package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// IncidentCreate 是故障单落库参数。
type IncidentCreate struct {
	No                 string
	Title              string
	Level              string
	Category           string
	Scope              string
	Tags               string
	Description        string
	ProjectID          *uint64
	EnvCode            string
	ReporterID         uint64
	OwnerID            uint64
	OwnerIDs           string
	OwnerManual        bool
	Source             string
	SourceTaskID       *uint64
	SourceItemID       *uint64
	SLAResponseMinutes *int
	CreatedBy          uint64
	At                 time.Time
}

// IncidentTimelineEntry 是故障时间线落库参数。
type IncidentTimelineEntry struct {
	IncidentID uint64
	EventType  string
	Content    string
	FromStatus string
	ToStatus   string
	ActorID    *uint64
	ActorName  string
	FromName   string
	ToName     string
	Reason     string
	At         time.Time
}

func (r *Repository) FindIncident(id uint64) (entity.Incident, error) {
	var it entity.Incident
	err := r.Get(&it, "SELECT * FROM incidents WHERE id = ?", id)
	return it, err
}

// FindIncidentForUpdateTx 事务内加行锁读取故障单：读-校验-写在同一把锁内，防止并发变更竞态。
func (r *Repository) FindIncidentForUpdateTx(tx *sqlx.Tx, id uint64) (entity.Incident, error) {
	var it entity.Incident
	err := tx.Get(&it, tx.Rebind("SELECT * FROM incidents WHERE id = ? FOR UPDATE"), id)
	return it, err
}

// IncidentSLAResponseMinutes 读取故障等级对应的响应时限。
func (r *Repository) IncidentSLAResponseMinutes(level string) (*int, error) {
	var sla entity.SLAPolicy
	if err := r.Get(&sla, "SELECT * FROM sla_policies WHERE level = ? AND enabled = ?", level, true); err != nil {
		return nil, err
	}
	v := sla.ResponseMinutes
	return &v, nil
}

// IncidentDictItem 按类型与编码读取字典项，可限定只取启用项。
func (r *Repository) IncidentDictItem(dictType, code string, onlyEnabled bool) (entity.DictItem, error) {
	var dict entity.DictItem
	sqlText := "SELECT * FROM dict_items WHERE dict_type = ? AND code = ?"
	args := []interface{}{dictType, code}
	if onlyEnabled {
		sqlText += " AND enabled = ?"
		args = append(args, true)
	}
	err := r.Get(&dict, sqlText, args...)
	return dict, err
}

func (r *Repository) InsertIncidentTx(tx *sqlx.Tx, p IncidentCreate) (uint64, error) {
	return dbx.InsertID(tx, `INSERT INTO incidents
		(incident_no, title, level, category, scope, tags, description, project_id, env_code, status,
		 reporter_id, owner_id, owner_ids, owner_manual, source, source_task_id, source_item_id,
		 resolution_reason, resolution_actions, resolution_root_cause, attribution,
		 dedupe_key, alert_name, alert_instance, alert_severity,
		 reopen_count, created_by, updated_by, version, sla_response_minutes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.No, p.Title, p.Level, p.Category, p.Scope, p.Tags, p.Description, p.ProjectID, p.EnvCode, "open",
		p.ReporterID, p.OwnerID, p.OwnerIDs, p.OwnerManual, p.Source, p.SourceTaskID, p.SourceItemID,
		"", "", "", "",
		nil, "", "", "",
		0, p.CreatedBy, p.CreatedBy, 0, p.SLAResponseMinutes, p.At, p.At)
}

func (r *Repository) AddIncidentTimeline(e IncidentTimelineEntry) error {
	return addIncidentTimeline(r.DB, e)
}

func (r *Repository) AddIncidentTimelineTx(tx *sqlx.Tx, e IncidentTimelineEntry) error {
	return addIncidentTimeline(tx, e)
}

func addIncidentTimeline(ex sqlExecer, e IncidentTimelineEntry) error {
	_, err := ex.Exec(ex.Rebind(`INSERT INTO incident_timelines
		(incident_id, event_type, content, from_status, to_status, actor_id, actor_name, from_name, to_name, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		e.IncidentID, e.EventType, e.Content, e.FromStatus, e.ToStatus, e.ActorID, e.ActorName,
		e.FromName, e.ToName, e.Reason, e.At)
	return err
}

// UpdateIncidentFields 按白名单字段更新故障单。
func (r *Repository) UpdateIncidentFields(id uint64, updates map[string]interface{}) error {
	set, args := dbx.BuildSet(updates)
	args = append(args, id)
	_, err := r.Exec("UPDATE incidents SET "+set+" WHERE id = ?", args...)
	return err
}

// UpdateIncidentFieldsTx 事务内按白名单字段更新故障单。
func (r *Repository) UpdateIncidentFieldsTx(tx *sqlx.Tx, id uint64, updates map[string]interface{}) error {
	set, args := dbx.BuildSet(updates)
	args = append(args, id)
	_, err := tx.Exec(tx.Rebind("UPDATE incidents SET "+set+" WHERE id = ?"), args...)
	return err
}

// DeleteIncidentTx 删除故障单及其处置时间线（用于检查项取消异常时清理关联故障单）。
func (r *Repository) DeleteIncidentTx(tx *sqlx.Tx, id uint64) error {
	if _, err := tx.Exec(tx.Rebind("DELETE FROM incident_timelines WHERE incident_id = ?"), id); err != nil {
		return err
	}
	_, err := tx.Exec(tx.Rebind("DELETE FROM incidents WHERE id = ?"), id)
	return err
}

func (r *Repository) CloseIncident(id uint64, reason, actions, rootCause, attribution string,
	closeMinutes int, responseMinutes *int, responseOK *bool, now time.Time, userID uint64) error {
	_, err := r.Exec(`UPDATE incidents SET status = ?, closed_at = ?, resolution_reason = ?,
		resolution_actions = ?, resolution_root_cause = ?, attribution = ?, close_minutes = ?,
		response_minutes = ?, response_ok = ?, first_response_at = COALESCE(first_response_at, ?),
		updated_by = ?, updated_at = ? WHERE id = ?`,
		"closed", now, reason, actions, rootCause, attribution, closeMinutes,
		responseMinutes, responseOK, now, userID, now, id)
	return err
}

// CloseIncidentTx 事务内关闭故障单。
func (r *Repository) CloseIncidentTx(tx *sqlx.Tx, id uint64, reason, actions, rootCause, attribution string,
	closeMinutes int, responseMinutes *int, responseOK *bool, now time.Time, userID uint64) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE incidents SET status = ?, closed_at = ?, resolution_reason = ?,
		resolution_actions = ?, resolution_root_cause = ?, attribution = ?, close_minutes = ?,
		response_minutes = ?, response_ok = ?, first_response_at = COALESCE(first_response_at, ?),
		updated_by = ?, updated_at = ? WHERE id = ?`),
		"closed", now, reason, actions, rootCause, attribution, closeMinutes,
		responseMinutes, responseOK, now, userID, now, id)
	return err
}

func (r *Repository) ReopenIncident(id uint64, reopenCount int, now time.Time, userID uint64) error {
	_, err := r.Exec(`UPDATE incidents SET status = ?, closed_at = NULL, reopen_count = ?,
		updated_by = ?, updated_at = ? WHERE id = ?`,
		"processing", reopenCount, userID, now, id)
	return err
}

func (r *Repository) HandoverIncident(id, ownerID uint64, ownerIDs string, now time.Time) error {
	_, err := r.Exec("UPDATE incidents SET owner_id = ?, owner_ids = ?, owner_manual = ?, updated_at = ? WHERE id = ?",
		ownerID, ownerIDs, true, now, id)
	return err
}

// AutoOwnerIncidents 读取未闭合且未手工指定的故障（责任人可随排班自动跟随）。
func (r *Repository) AutoOwnerIncidents() ([]entity.Incident, error) {
	var items []entity.Incident
	err := r.Select(&items,
		"SELECT id, owner_id, owner_ids FROM incidents WHERE status <> 'closed' AND owner_manual = ?", false)
	return items, err
}

// IncidentTask 读取转故障单所需的巡检任务。
func (r *Repository) IncidentTask(id uint64) (entity.Task, error) {
	var task entity.Task
	err := r.Get(&task, "SELECT * FROM tasks WHERE id = ?", id)
	return task, err
}

// IncidentTaskItem 读取转故障单所需的检查项。
func (r *Repository) IncidentTaskItem(id uint64) (entity.TaskItem, error) {
	var item entity.TaskItem
	err := r.Get(&item, "SELECT * FROM task_items WHERE id = ?", id)
	return item, err
}

func (r *Repository) AttachIncidentToTaskItemTx(tx *sqlx.Tx, itemID, incidentID uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE task_items SET incident_id = ?, updated_at = ? WHERE id = ?"),
		incidentID, now, itemID)
	return err
}

func (r *Repository) StartIncidentSourceTaskTx(tx *sqlx.Tx, taskID uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE tasks SET status = ?, updated_at = ? WHERE id = ? AND status = ?"),
		"doing", now, taskID, "todo")
	return err
}

// InsertIncidentDirtyRange 登记需要重算的统计区间。
func (r *Repository) InsertIncidentDirtyRange(start, end, reason, sourceType string, sourceID *uint64) error {
	_, err := r.Exec(`INSERT INTO stat_dirty_ranges
		(start_date, end_date, reason, source_type, source_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, start, end, reason, sourceType, sourceID, time.Now())
	return err
}
