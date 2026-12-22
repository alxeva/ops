package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// PlanTemplateRecord 是周期计划模板写入所需字段。
type PlanTemplateRecord struct {
	ID               uint64
	Title            string
	Category         string
	Description      string
	OperationProcess string
	Freq             string
	IntervalVal      int
	Weekdays         entity.IDList
	MonthDays        entity.IDList
	TaskTime         string
	OwnerMode        string
	OwnerIDs         entity.IDList
	StartDate        string
	EndDate          *string
	Items            entity.CodeList
	SkipWeekend      bool
	SkipHoliday      bool
	ProjectID        *uint64
	EnvCode          string
	Active           bool
	Version          int
	Operator         uint64
}

func (r *Repository) PlanTemplateByID(id uint64) (entity.PlanTaskTemplate, error) {
	var tpl entity.PlanTaskTemplate
	err := r.Get(&tpl, "SELECT * FROM plan_task_templates WHERE id = ? AND deleted_at IS NULL", id)
	return tpl, err
}

// PlanTemplatesAll 读取全部未删除的周期计划模板（含停用，供管理列表使用）。
func (r *Repository) PlanTemplatesAll() ([]entity.PlanTaskTemplate, error) {
	var out []entity.PlanTaskTemplate
	err := r.Select(&out, "SELECT * FROM plan_task_templates WHERE deleted_at IS NULL ORDER BY id DESC")
	return out, err
}

// ActivePlanTemplates 读取全部启用的周期计划模板（供生成任务使用）。
func (r *Repository) ActivePlanTemplates() ([]entity.PlanTaskTemplate, error) {
	var out []entity.PlanTaskTemplate
	err := r.Select(&out, "SELECT * FROM plan_task_templates WHERE active = ? AND deleted_at IS NULL", true)
	return out, err
}

func (r *Repository) InsertPlanTemplateTx(tx *sqlx.Tx, rec PlanTemplateRecord, now time.Time) (uint64, error) {
	return dbx.InsertID(tx, `INSERT INTO plan_task_templates
		(title, category, description, operation_process, freq, interval_val, weekdays, month_days, task_time,
		 owner_mode, owner_ids, start_date, end_date, items, skip_weekend, skip_holiday, project_id, env_code, active,
		 created_by, updated_by, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		rec.Title, rec.Category, rec.Description, rec.OperationProcess, rec.Freq, rec.IntervalVal, rec.Weekdays,
		rec.MonthDays, rec.TaskTime, rec.OwnerMode, rec.OwnerIDs, rec.StartDate, rec.EndDate, rec.Items,
		rec.SkipWeekend, rec.SkipHoliday, rec.ProjectID, rec.EnvCode, rec.Active, rec.Operator, rec.Operator, now, now)
}

func (r *Repository) UpdatePlanTemplateTx(tx *sqlx.Tx, rec PlanTemplateRecord, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE plan_task_templates
		SET title = ?, category = ?, description = ?, operation_process = ?, freq = ?, interval_val = ?,
			weekdays = ?, month_days = ?, task_time = ?, owner_mode = ?, owner_ids = ?, start_date = ?,
			end_date = ?, items = ?, skip_weekend = ?, skip_holiday = ?, project_id = ?, env_code = ?, active = ?,
			version = ?, updated_by = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`),
		rec.Title, rec.Category, rec.Description, rec.OperationProcess, rec.Freq, rec.IntervalVal,
		rec.Weekdays, rec.MonthDays, rec.TaskTime, rec.OwnerMode, rec.OwnerIDs, rec.StartDate,
		rec.EndDate, rec.Items, rec.SkipWeekend, rec.SkipHoliday, rec.ProjectID, rec.EnvCode, rec.Active,
		rec.Version+1, rec.Operator, now, rec.ID)
	return err
}

// SetPlanTemplateActive 启停周期计划模板。
func (r *Repository) SetPlanTemplateActive(id uint64, active bool, operator uint64, now time.Time) (int64, error) {
	res, err := r.Exec(`UPDATE plan_task_templates SET active = ?, updated_by = ?, updated_at = ?,
		version = version + 1 WHERE id = ? AND deleted_at IS NULL`, active, operator, now, id)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// SoftDeletePlanTemplate 软删除周期计划模板。
func (r *Repository) SoftDeletePlanTemplate(id uint64, now time.Time) error {
	_, err := r.Exec("UPDATE plan_task_templates SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL", now, now, id)
	return err
}

// IsHoliday 判断某日期是否落在节假日区间内（holidays 表）。
func (r *Repository) IsHoliday(date string) (bool, error) {
	var n int64
	err := r.Get(&n, "SELECT COUNT(*) FROM holidays WHERE start_date <= ? AND end_date >= ?", date, date)
	return n > 0, err
}
