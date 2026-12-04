package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// ImprovementCreate 是改进项落库参数。
type ImprovementCreate struct {
	No               string
	Title            string
	Description      string
	RootCause        string
	Measure          string
	ProjectID        uint64
	Priority         string
	DueDate          string
	SubmittedBy      uint64
	OwnerID          *uint64
	SourceIncidentID *uint64
	At               time.Time
}

// ImprovementLogEntry 是改进日志落库参数。
type ImprovementLogEntry struct {
	ImprovementID uint64
	LogType       string
	Content       string
	FromStatus    string
	ToStatus      string
	ActorID       uint64
	ActorName     string
	At            time.Time
}

func (r *Repository) FindImprovement(id uint64) (entity.Improvement, error) {
	var it entity.Improvement
	err := r.Get(&it, "SELECT * FROM improvements WHERE id = ? AND deleted_at IS NULL", id)
	return it, err
}

func (r *Repository) InsertImprovementTx(tx *sqlx.Tx, p ImprovementCreate) (uint64, error) {
	return dbx.InsertID(tx, `INSERT INTO improvements
		(improvement_no, title, description, root_cause, measure, project_id, priority, due_date,
		 status, submitted_by, submitted_at, owner_id, review_note, verify_conclusion,
		 source_incident_id, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.No, p.Title, p.Description, p.RootCause, p.Measure, p.ProjectID, p.Priority, p.DueDate,
		"pending", p.SubmittedBy, p.At, p.OwnerID, "", "", p.SourceIncidentID, 0, p.At, p.At)
}

func (r *Repository) AddImprovementLog(e ImprovementLogEntry) error {
	return addImprovementLog(r.DB, e)
}

func (r *Repository) AddImprovementLogTx(tx *sqlx.Tx, e ImprovementLogEntry) error {
	return addImprovementLog(tx, e)
}

func addImprovementLog(ex sqlExecer, e ImprovementLogEntry) error {
	_, err := ex.Exec(ex.Rebind(`INSERT INTO improvement_logs
		(improvement_id, log_type, content, from_status, to_status, actor_id, actor_name, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		e.ImprovementID, e.LogType, e.Content, e.FromStatus, e.ToStatus, e.ActorID, e.ActorName, e.At)
	return err
}

// UpdateImprovementFields 按白名单字段更新改进项。
func (r *Repository) UpdateImprovementFields(id uint64, updates map[string]interface{}) error {
	set, args := dbx.BuildSet(updates)
	args = append(args, id)
	_, err := r.Exec("UPDATE improvements SET "+set+" WHERE id = ? AND deleted_at IS NULL", args...)
	return err
}

// UpdateImprovementFieldsTx 在事务内按白名单字段更新改进项。
func (r *Repository) UpdateImprovementFieldsTx(tx *sqlx.Tx, id uint64, updates map[string]interface{}) error {
	set, args := dbx.BuildSet(updates)
	args = append(args, id)
	_, err := tx.Exec(tx.Rebind("UPDATE improvements SET "+set+" WHERE id = ? AND deleted_at IS NULL"), args...)
	return err
}

func (r *Repository) ApproveImprovementTx(tx *sqlx.Tx, id, ownerID, reviewerID uint64, dueDate, comment string, at time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE improvements SET status = ?, owner_id = ?, due_date = ?,
		reviewed_by = ?, reviewed_at = ?, review_note = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`),
		"ongoing", ownerID, dueDate, reviewerID, at, comment, at, id)
	return err
}

func (r *Repository) RejectImprovementTx(tx *sqlx.Tx, id, reviewerID uint64, comment string, at time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE improvements SET status = ?, reviewed_by = ?,
		reviewed_at = ?, review_note = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`),
		"rejected", reviewerID, at, comment, at, id)
	return err
}
