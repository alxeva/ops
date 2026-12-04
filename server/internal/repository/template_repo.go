package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// TemplateRecord 是巡检模板写入所需字段。
type TemplateRecord struct {
	ID       uint64
	Name     string
	Freq     string
	ShiftIDs entity.IDList // 空 = 全部班次
	OwnerIDs entity.IDList // 空 = 当班人共担
	ProjectID *uint64
	EnvCode   string
	Active    bool
	Version   int
	Operator  uint64
}

func (r *Repository) TemplateByIDTx(tx *sqlx.Tx, id uint64) (entity.InspectionTemplate, error) {
	var tpl entity.InspectionTemplate
	err := tx.Get(&tpl, tx.Rebind("SELECT * FROM inspection_templates WHERE id = ? AND deleted_at IS NULL"), id)
	return tpl, err
}

// TemplateByID 读取单个模板（非事务版）。
func (r *Repository) TemplateByID(id uint64) (entity.InspectionTemplate, error) {
	var tpl entity.InspectionTemplate
	err := r.Get(&tpl, "SELECT * FROM inspection_templates WHERE id = ? AND deleted_at IS NULL", id)
	return tpl, err
}

// TemplateItemsByTemplateID 读取单个模板的检查项。
func (r *Repository) TemplateItemsByTemplateID(templateID uint64) ([]entity.TemplateItem, error) {
	return r.TemplateItemsByTemplateIDs([]uint64{templateID})
}

func (r *Repository) UpdateTemplateTx(tx *sqlx.Tx, rec TemplateRecord) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE inspection_templates
		SET name = ?, freq = ?, shift_ids = ?, owner_ids = ?, project_id = ?, env_code = ?, active = ?,
			version = ?, updated_by = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`),
		rec.Name, rec.Freq, rec.ShiftIDs, rec.OwnerIDs, rec.ProjectID, rec.EnvCode, rec.Active,
		rec.Version+1, rec.Operator, time.Now(), rec.ID)
	return err
}

func (r *Repository) DeleteTemplateItemsTx(tx *sqlx.Tx, templateID uint64) error {
	_, err := tx.Exec(tx.Rebind("DELETE FROM template_items WHERE template_id = ?"), templateID)
	return err
}

func (r *Repository) InsertTemplateTx(tx *sqlx.Tx, rec TemplateRecord) (uint64, error) {
	now := time.Now()
	return dbx.InsertID(tx, `INSERT INTO inspection_templates
		(name, freq, shift_ids, owner_ids, project_id, env_code, active, created_by, updated_by, version,
		 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.Name, rec.Freq, rec.ShiftIDs, rec.OwnerIDs, rec.ProjectID, rec.EnvCode, rec.Active,
		rec.Operator, rec.Operator, 1, now, now)
}

func (r *Repository) InsertTemplateItemTx(tx *sqlx.Tx, templateID uint64, sortNo int, title string, required bool, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`INSERT INTO template_items
		(template_id, sort_no, title, required, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`),
		templateID, sortNo, title, required, now, now)
	return err
}

// SetTemplateActive 启停模板。
func (r *Repository) SetTemplateActive(id uint64, active bool, operator uint64, now time.Time) (int64, error) {
	res, err := r.Exec(`UPDATE inspection_templates SET active = ?, updated_by = ?, updated_at = ?,
		version = version + 1 WHERE id = ? AND deleted_at IS NULL`, active, operator, now, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// CountTasksByTemplate 统计引用模板的任务数。
func (r *Repository) CountTasksByTemplate(id uint64) int64 {
	var n int64
	_ = r.Get(&n, "SELECT COUNT(*) FROM tasks WHERE template_id = ?", id)
	return n
}

// SoftDeleteTemplate 软删除模板。
func (r *Repository) SoftDeleteTemplate(id uint64, now time.Time) error {
	_, err := r.Exec("UPDATE inspection_templates SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", now, id)
	return err
}
