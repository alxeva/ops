package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
)

// PlanRecord 是排班计划写入所需字段。
type PlanRecord struct {
	ID          uint64
	Name        string
	UserIDs     []uint64
	ShiftID     uint64
	Freq        string
	Weekdays    string
	Interval    int
	StartDate   string
	EndDate     string
	SkipHoliday bool
	SkipWeekend bool
	Enabled     bool
	OperatorID  uint64
	Version     int
}

func (r *Repository) PlanByID(id uint64) (entity.SchedulePlan, error) {
	var plan entity.SchedulePlan
	err := r.Get(&plan, "SELECT * FROM schedule_plans WHERE id = ? AND deleted_at IS NULL", id)
	return plan, err
}

func (r *Repository) PlanByIDTx(tx *sqlx.Tx, id uint64) (entity.SchedulePlan, error) {
	var plan entity.SchedulePlan
	err := tx.Get(&plan, tx.Rebind("SELECT * FROM schedule_plans WHERE id = ? AND deleted_at IS NULL"), id)
	return plan, err
}

func (r *Repository) InsertPlanTx(tx *sqlx.Tx, rec PlanRecord) (uint64, error) {
	now := time.Now()
	return dbx.InsertID(tx, `INSERT INTO schedule_plans
		(name, user_ids, shift_id, freq, weekdays, repeat_interval, start_date, end_date, skip_holiday, skip_weekend, enabled,
		 created_at, updated_at, created_by, updated_by, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.Name, idsJSON(rec.UserIDs), rec.ShiftID, rec.Freq, rec.Weekdays, rec.Interval, rec.StartDate, rec.EndDate, rec.SkipHoliday, rec.SkipWeekend, true,
		now, now, rec.OperatorID, rec.OperatorID, 0)
}

func (r *Repository) UpdatePlanTx(tx *sqlx.Tx, rec PlanRecord) (int64, error) {
	const set = `name = ?, user_ids = ?, shift_id = ?, freq = ?, weekdays = ?, repeat_interval = ?, start_date = ?, end_date = ?,
		skip_holiday = ?, skip_weekend = ?, enabled = ?, updated_by = ?, updated_at = ?, version = version + 1`
	now := time.Now()
	if rec.Version > 0 {
		res, err := tx.Exec(tx.Rebind("UPDATE schedule_plans SET "+set+" WHERE id = ? AND version = ?"),
			rec.Name, idsJSON(rec.UserIDs), rec.ShiftID, rec.Freq, rec.Weekdays, rec.Interval, rec.StartDate, rec.EndDate, rec.SkipHoliday, rec.SkipWeekend,
			rec.Enabled, rec.OperatorID, now, rec.ID, rec.Version)
		if err != nil {
			return 0, err
		}
		return res.RowsAffected()
	}
	res, err := tx.Exec(tx.Rebind("UPDATE schedule_plans SET "+set+" WHERE id = ? AND deleted_at IS NULL"),
		rec.Name, idsJSON(rec.UserIDs), rec.ShiftID, rec.Freq, rec.Weekdays, rec.Interval, rec.StartDate, rec.EndDate, rec.SkipHoliday, rec.SkipWeekend,
		rec.Enabled, rec.OperatorID, now, rec.ID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// idsJSON 把成员 ID 列表编码成 JSON 数组文本。
func idsJSON(ids []uint64) string {
	if len(ids) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

func (r *Repository) SetPlanEnabled(id uint64, enabled bool, now time.Time) error {
	_, err := r.Exec("UPDATE schedule_plans SET enabled = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		enabled, now, id)
	return err
}

func (r *Repository) SoftDeletePlan(id uint64, now time.Time) error {
	_, err := r.Exec("UPDATE schedule_plans SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", now, id)
	return err
}

// EnabledPlans 读取全部未删除且启用的排班计划（用于排班时间冲突校验）。
func (r *Repository) EnabledPlans() ([]entity.SchedulePlan, error) {
	var plans []entity.SchedulePlan
	err := r.Select(&plans, "SELECT * FROM schedule_plans WHERE enabled = ? AND deleted_at IS NULL", true)
	return plans, err
}

func (r *Repository) ShiftByID(id uint64) (entity.Shift, error) {
	var shift entity.Shift
	err := r.Get(&shift, "SELECT * FROM shifts WHERE id = ? AND deleted_at IS NULL", id)
	return shift, err
}

// AddHistory 写入一条排班变更历史。
func (r *Repository) AddHistory(p principal.Principal, bizType, action, bizDate, targetID, label, note string) error {
	_, err := r.Exec(`INSERT INTO schedule_histories
		(biz_type, action, biz_date, target_id, target_label, before_snapshot, after_snapshot, note,
		 operator_id, operator_name, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		bizType, action, bizDate, targetID, label, "", "", note, p.UserID, p.Name, time.Now())
	return err
}

// HolidayRecord 是节假日写入所需字段。
type HolidayRecord struct {
	ID        uint64
	Name      string
	StartDate string
	EndDate   string
	Operator  uint64
}

func (r *Repository) HolidayByID(id uint64) (entity.Holiday, error) {
	var h entity.Holiday
	err := r.Get(&h, "SELECT * FROM holidays WHERE id = ?", id)
	return h, err
}

func (r *Repository) InsertHoliday(rec HolidayRecord) (uint64, error) {
	now := time.Now()
	return r.InsertID(`INSERT INTO holidays
		(name, start_date, end_date, created_by, updated_by, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.Name, rec.StartDate, rec.EndDate, rec.Operator, rec.Operator, 0, now, now)
}

func (r *Repository) UpdateHoliday(rec HolidayRecord, version int) (int64, error) {
	now := time.Now()
	const set = `name = ?, start_date = ?, end_date = ?, updated_by = ?, updated_at = ?, version = version + 1`
	if version > 0 {
		res, err := r.Exec("UPDATE holidays SET "+set+" WHERE id = ? AND version = ?",
			rec.Name, rec.StartDate, rec.EndDate, rec.Operator, now, rec.ID, version)
		if err != nil {
			return 0, err
		}
		return res.RowsAffected()
	}
	res, err := r.Exec("UPDATE holidays SET "+set+" WHERE id = ?",
		rec.Name, rec.StartDate, rec.EndDate, rec.Operator, now, rec.ID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *Repository) DeleteHoliday(id uint64) error {
	_, err := r.Exec("DELETE FROM holidays WHERE id = ?", id)
	return err
}

// OverlappingHolidays 读取与给定区间有交集的节假日（排除自身）。
func (r *Repository) OverlappingHolidays(excludeID uint64, start, end string) ([]entity.Holiday, error) {
	var items []entity.Holiday
	err := r.Select(&items,
		"SELECT * FROM holidays WHERE id <> ? AND start_date <= ? AND end_date >= ?",
		excludeID, end, start)
	return items, err
}

// EntryUpdate 是当班记录的写入字段。
type EntryUpdate struct {
	UserID   uint64
	PlanID   *uint64
	Source   string
	Status   string
	LeaveID  *uint64
	AdjustID *uint64
	Now      time.Time
}

func (r *Repository) EntriesByDate(date string) ([]entity.ScheduleEntry, error) {
	var out []entity.ScheduleEntry
	err := r.Select(&out, "SELECT * FROM schedule_entries WHERE entry_date = ?", date)
	return out, err
}

// TodayDutyShiftIDs 返回某人某天实际在班（status=normal）的班次 ID。
func (r *Repository) TodayDutyShiftIDs(userID uint64, date string) ([]uint64, error) {
	var out []uint64
	err := r.Select(&out, "SELECT shift_id FROM schedule_entries WHERE entry_date = ? AND user_id = ? AND status = 'normal'", date, userID)
	return out, err
}

// InsertCheckinsIgnore 批量写入签到（唯一键去重），返回实际新增条数。
// INSERT IGNORE 为 MySQL 语法，Postgres 用 ON CONFLICT DO NOTHING。
func (r *Repository) InsertCheckinsIgnore(date string, userID uint64, shiftIDs []uint64, source string, now time.Time) (int, error) {
	if len(shiftIDs) == 0 {
		return 0, nil
	}
	stmt := `INSERT INTO duty_checkins (checkin_date, user_id, shift_id, source, checked_at) VALUES (?, ?, ?, ?, ?)`
	if r.DB.DriverName() == "postgres" {
		stmt += " ON CONFLICT DO NOTHING"
	} else {
		stmt = "INSERT IGNORE " + stmt[7:]
	}
	var affected int64
	err := r.TxX(context.Background(), func(tx *sqlx.Tx) error {
		for _, sid := range shiftIDs {
			res, err := tx.Exec(tx.Rebind(stmt), date, userID, sid, source, now)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			affected += n
		}
		return nil
	})
	return int(affected), err
}

func (r *Repository) EntriesByDateTx(tx *sqlx.Tx, date string) ([]entity.ScheduleEntry, error) {
	var out []entity.ScheduleEntry
	err := tx.Select(&out, tx.Rebind("SELECT * FROM schedule_entries WHERE entry_date = ?"), date)
	return out, err
}

func (r *Repository) EntriesByDateShiftTx(tx *sqlx.Tx, date string, shiftID uint64) ([]entity.ScheduleEntry, error) {
	var out []entity.ScheduleEntry
	err := tx.Select(&out, tx.Rebind(
		"SELECT * FROM schedule_entries WHERE entry_date = ? AND shift_id = ?"), date, shiftID)
	return out, err
}

// LeaveOwnersTx 批量读取请假单所属人员。
func (r *Repository) LeaveOwnersTx(tx *sqlx.Tx, ids []uint64) (map[uint64]uint64, error) {
	out := map[uint64]uint64{}
	if len(ids) == 0 {
		return out, nil
	}
	query, args, err := sqlx.In("SELECT id, user_id FROM leave_requests WHERE id IN (?)", ids)
	if err != nil {
		return out, err
	}
	var rows []struct {
		ID     uint64 `db:"id"`
		UserID uint64 `db:"user_id"`
	}
	if err := tx.Select(&rows, tx.Rebind(query), args...); err != nil {
		return out, err
	}
	for _, row := range rows {
		out[row.ID] = row.UserID
	}
	return out, nil
}

func (r *Repository) UpdateScheduleEntryTx(tx *sqlx.Tx, id uint64, e EntryUpdate) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE schedule_entries SET user_id = ?, plan_id = ?, source = ?,
		status = ?, leave_id = ?, adjust_id = ?, updated_at = ? WHERE id = ?`),
		e.UserID, e.PlanID, e.Source, e.Status, e.LeaveID, e.AdjustID, e.Now, id)
	return err
}

func (r *Repository) InsertScheduleEntryTx(tx *sqlx.Tx, date string, plannedUserID, shiftID uint64, e EntryUpdate) error {
	_, err := tx.Exec(tx.Rebind(`INSERT INTO schedule_entries
		(entry_date, user_id, planned_user_id, shift_id, plan_id, source, status, leave_id, adjust_id,
		 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		date, e.UserID, plannedUserID, shiftID, e.PlanID, e.Source, e.Status, e.LeaveID, e.AdjustID,
		e.Now, e.Now)
	return err
}

func (r *Repository) DeleteScheduleEntryTx(tx *sqlx.Tx, id uint64) error {
	_, err := tx.Exec(tx.Rebind("DELETE FROM schedule_entries WHERE id = ?"), id)
	return err
}

// InsertAdjustmentTx 写入一条手工调班记录。
func (r *Repository) InsertAdjustmentTx(tx *sqlx.Tx, adj entity.DutyAdjustment) (uint64, error) {
	return dbx.InsertID(tx, `INSERT INTO duty_adjustments
		(adjust_date, action, shift_id, plan_id, from_user_id, to_user_id, reason,
		 before_snapshot, after_snapshot, operator_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		adj.AdjustDate, adj.Action, adj.ShiftID, adj.PlanID, adj.FromUserID, adj.ToUserID, adj.Reason,
		adj.BeforeSnapshot, adj.AfterSnapshot, adj.OperatorID, time.Now())
}
