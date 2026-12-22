package repository

import (
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

const taskInsertSQL = `INSERT INTO tasks
	(task_no, kind, category, title, template_id, plan_template_id, project_id, env_code, shift_id, task_date, task_time,
	 assignee_id, origin_assignee_id, executor_ids, status, description, operation_process, execution_result, note, completed_at, completed_by, cancelled_at,
	 cancelled_by, cancel_reason, reassigned_from, item_total, item_done, required_total,
	 required_done, abnormal_total, dedupe_key, created_at, updated_at, created_by, updated_by, version)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, NULL, NULL, NULL, ?, NULL, ?, 0, ?, 0, 0, ?, ?, ?, ?, ?, 0)`

// TaskInsert 是任务新建所需字段。
type TaskInsert struct {
	TaskNo           string
	Kind             string
	Category         string
	Title            string
	TemplateID       *uint64
	PlanTemplateID   *uint64
	ProjectID        *uint64
	EnvCode          string
	ShiftID          *uint64
	TaskDate         string
	TaskTime         string
	AssigneeID       uint64
	OriginAssigneeID uint64
	ExecutorIDs      entity.IDList
	Status           string
	Description      string
	OperationProcess string
	ExecutionResult  string
	Note             string
	CancelReason     string
	ItemTotal        int
	ItemDone         int
	RequiredTotal    int
	RequiredDone     int
	DedupeKey        *string
	CreatedBy        uint64
	UpdatedBy        uint64
	Now              time.Time
}

func (r *Repository) TaskByID(id uint64) (entity.Task, error) {
	var t entity.Task
	err := r.Get(&t, "SELECT * FROM tasks WHERE id = ?", id)
	return t, err
}

func (r *Repository) TaskItemByID(id uint64) (entity.TaskItem, error) {
	var it entity.TaskItem
	err := r.Get(&it, "SELECT * FROM task_items WHERE id = ?", id)
	return it, err
}

func (r *Repository) TaskItemsByTaskID(taskID uint64) ([]entity.TaskItem, error) {
	var items []entity.TaskItem
	err := r.Select(&items, "SELECT * FROM task_items WHERE task_id = ?", taskID)
	return items, err
}

// UpdateTaskItemExec 更新检查项填写结果并递增版本。
func (r *Repository) UpdateTaskItemExec(itemID uint64, version int, abnormal bool, result string, now time.Time) (int64, error) {
	res, err := r.Exec(`UPDATE task_items SET done = ?, abnormal = ?, result = ?, done_at = ?,
		version = version + 1 WHERE id = ? AND version = ?`, true, abnormal, result, now, itemID, version)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ResetTaskItemExec 将已提交的检查项重置为未检查状态（撤销提交）。
func (r *Repository) ResetTaskItemExec(itemID uint64, now time.Time) error {
	_, err := r.Exec(`UPDATE task_items SET done = ?, abnormal = ?, result = '', incident_id = NULL,
		done_at = NULL, version = version + 1, updated_at = ? WHERE id = ?`, false, false, now, itemID)
	return err
}

// UnlinkIncidentTx 解除检查项与故障单的关联，并恢复为未提交（未检查）状态。
func (r *Repository) UnlinkIncidentTx(tx *sqlx.Tx, itemID uint64) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE task_items
		SET incident_id = NULL, abnormal = ?, done = ?, result = '', done_at = NULL, version = version + 1
		WHERE id = ?`), false, false, itemID)
	return err
}

// RecalcTaskExec 按检查项统计回写任务进度。
func (r *Repository) RecalcTaskExec(taskID uint64, total, done, reqTotal, reqDone, abnormal int, status string, operatorID uint64) error {
	_, err := r.Exec(`UPDATE tasks SET item_total = ?, item_done = ?, required_total = ?, required_done = ?,
		abnormal_total = ?, status = ?, updated_by = ? WHERE id = ? AND status IN (?, ?)`,
		total, done, reqTotal, reqDone, abnormal, status, operatorID, taskID, "todo", "doing")
	return err
}

func (r *Repository) CompleteTaskExec(taskID uint64, operatorID uint64, now time.Time) error {
	_, err := r.Exec("UPDATE tasks SET status = ?, completed_at = ?, completed_by = ?, updated_by = ? WHERE id = ?",
		"done", now, operatorID, operatorID, taskID)
	return err
}

// CompleteOperationTaskExec 保存操作类任务的整段执行结果并直接关单。
func (r *Repository) CompleteOperationTaskExec(taskID uint64, result string, operatorID uint64, now time.Time) error {
	_, err := r.Exec(`UPDATE tasks SET execution_result = ?, status = ?, completed_at = ?, completed_by = ?, updated_by = ?
		WHERE id = ? AND status IN (?, ?)`, result, "done", now, operatorID, operatorID, taskID, "todo", "doing")
	return err
}

// CancelTaskExec 用户取消任务，释放去重键以便补生成。
func (r *Repository) CancelTaskExec(taskID uint64, operatorID uint64, reason string, now time.Time) error {
	_, err := r.Exec(`UPDATE tasks SET status = ?, cancelled_at = ?, cancelled_by = ?, cancel_reason = ?,
		dedupe_key = NULL, updated_by = ? WHERE id = ?`,
		"cancelled", now, operatorID, reason, operatorID, taskID)
	return err
}

// HandoverTx 转派任务并记录交接（事务版）。
func (r *Repository) HandoverTx(tx *sqlx.Tx, taskID, fromUserID, toUserID, operatorID uint64, reason string) error {
	if _, err := tx.Exec(tx.Rebind(
		"UPDATE tasks SET assignee_id = ?, reassigned_from = ?, updated_by = ? WHERE id = ?"),
		toUserID, fromUserID, operatorID, taskID); err != nil {
		return err
	}
	_, err := tx.Exec(tx.Rebind(`INSERT INTO task_handovers
		(task_id, from_user_id, to_user_id, reason, operated_by, created_at) VALUES (?, ?, ?, ?, ?, ?)`),
		taskID, fromUserID, toUserID, reason, operatorID, time.Now())
	return err
}

// AutoReassignTx 系统自动改派（不记录 updated_by），同步刷新执行对象。
func (r *Repository) AutoReassignTx(tx *sqlx.Tx, taskID, fromUserID, toUserID uint64, reason string, executors entity.IDList) error {
	if _, err := tx.Exec(tx.Rebind(
		"UPDATE tasks SET assignee_id = ?, reassigned_from = ?, executor_ids = ? WHERE id = ?"),
		toUserID, fromUserID, executors, taskID); err != nil {
		return err
	}
	_, err := tx.Exec(tx.Rebind(`INSERT INTO task_handovers
		(task_id, from_user_id, to_user_id, reason, operated_by, created_at) VALUES (?, ?, ?, ?, ?, ?)`),
		taskID, fromUserID, toUserID, reason, 0, time.Now())
	return err
}

func (r *Repository) ProjectByID(id uint64) (entity.Project, error) {
	var p entity.Project
	err := r.Get(&p, "SELECT * FROM projects WHERE id = ? AND deleted_at IS NULL", id)
	return p, err
}

// InsertTaskTx 新增任务（事务版）。
func (r *Repository) InsertTaskTx(tx *sqlx.Tx, in TaskInsert) (uint64, error) {
	return dbx.InsertID(tx, taskInsertSQL,
		in.TaskNo, in.Kind, in.Category, in.Title, in.TemplateID, in.PlanTemplateID, in.ProjectID, in.EnvCode, in.ShiftID, in.TaskDate, in.TaskTime,
		in.AssigneeID, in.OriginAssigneeID, in.ExecutorIDs, in.Status, in.Description, in.OperationProcess, in.ExecutionResult, in.Note, in.CancelReason,
		in.ItemTotal, in.RequiredTotal, in.DedupeKey, in.Now, in.Now, in.CreatedBy, in.UpdatedBy)
}

// PlanTemplateInstances 读取某周期计划模板生成的任务实例（最新在前，供详情页展示执行历史）。
func (r *Repository) PlanTemplateInstances(templateID uint64, limit int) ([]entity.Task, error) {
	var out []entity.Task
	err := r.Select(&out, "SELECT * FROM tasks WHERE plan_template_id = ? ORDER BY task_date DESC, task_time DESC, id DESC LIMIT ?",
		templateID, limit)
	return out, err
}

// InsertPlanItemsTx 写入计划任务的检查项。
func (r *Repository) InsertPlanItemsTx(tx *sqlx.Tx, taskID uint64, titles []string, now time.Time) error {
	ph := make([]string, 0, len(titles))
	args := make([]interface{}, 0, len(titles)*10)
	for i, title := range titles {
		ph = append(ph, "(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
		args = append(args, taskID, i+1, title, true, false, false, "", 0, now, now)
	}
	if len(ph) == 0 {
		return nil
	}
	_, err := tx.Exec(tx.Rebind(`INSERT INTO task_items
		(task_id, sort_no, title, required, done, abnormal, result, version, created_at, updated_at)
		VALUES `+strings.Join(ph, ", ")), args...)
	return err
}

// TasksByTemplateDate 读取某模板某日的生成任务（含已取消，用于槽位比对）。
func (r *Repository) TasksByTemplateDate(templateID uint64, date string) ([]entity.Task, error) {
	var out []entity.Task
	err := r.Select(&out, "SELECT * FROM tasks WHERE template_id = ? AND task_date = ? AND kind = ?",
		templateID, date, "cycle")
	return out, err
}

// UpdateGeneratedTaskTx 原位刷新生成任务的基础信息（标题/环境/时间/检查项统计），仅限未开始的任务。
func (r *Repository) UpdateGeneratedTaskTx(tx *sqlx.Tx, taskID uint64, title, envCode, taskTime string, itemTotal, requiredTotal int, executors entity.IDList, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE tasks SET title = ?, env_code = ?, task_time = ?, item_total = ?,
		required_total = ?, executor_ids = ?, updated_at = ? WHERE id = ? AND status = ?`),
		title, envCode, taskTime, itemTotal, requiredTotal, executors, now, taskID, "todo")
	return err
}

// UpdateTaskExecutorsExec 刷新任务执行对象（当班同步用）。
func (r *Repository) UpdateTaskExecutorsExec(taskID uint64, executors entity.IDList, now time.Time) error {
	_, err := r.Exec("UPDATE tasks SET executor_ids = ?, updated_at = ? WHERE id = ?",
		executors, now, taskID)
	return err
}

// DeleteGeneratedItemsTx 删除生成任务的检查项（重建前调用）。
func (r *Repository) DeleteGeneratedItemsTx(tx *sqlx.Tx, taskID uint64) error {
	_, err := tx.Exec("DELETE FROM task_items WHERE task_id = ?", taskID)
	return err
}

// InsertGeneratedItemsTx 按模板检查项写入生成任务的检查项。
func (r *Repository) InsertGeneratedItemsTx(tx *sqlx.Tx, taskID uint64, items []entity.TemplateItem, now time.Time) error {
	ph := make([]string, 0, len(items))
	args := make([]interface{}, 0, len(items)*9)
	for _, it := range items {
		ph = append(ph, "(?, ?, ?, ?, ?, ?, ?, '', 0, ?, ?)")
		args = append(args, taskID, it.ID, it.SortNo, it.Title, it.Required, false, false, now, now)
	}
	if len(ph) == 0 {
		return nil
	}
	_, err := tx.Exec(tx.Rebind(`INSERT INTO task_items
		(task_id, source_item_id, sort_no, title, required, done, abnormal, result, version, created_at, updated_at)
		VALUES `+strings.Join(ph, ", ")), args...)
	return err
}

// ActiveTemplates 读取启用的巡检模板。
func (r *Repository) ActiveTemplates() ([]entity.InspectionTemplate, error) {
	var out []entity.InspectionTemplate
	err := r.Select(&out, "SELECT * FROM inspection_templates WHERE active = ? AND deleted_at IS NULL", true)
	return out, err
}

// TemplateItemsByTemplateIDs 批量读取模板检查项。
func (r *Repository) TemplateItemsByTemplateIDs(ids []uint64) ([]entity.TemplateItem, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In("SELECT * FROM template_items WHERE template_id IN (?) ORDER BY template_id, sort_no", ids)
	if err != nil {
		return nil, err
	}
	var items []entity.TemplateItem
	err = r.Select(&items, query, args...)
	return items, err
}

// ProjectStatuses 批量读取项目状态。
func (r *Repository) ProjectStatuses(ids []uint64) (map[uint64]string, error) {
	out := map[uint64]string{}
	if len(ids) == 0 {
		return out, nil
	}
	query, args, err := sqlx.In("SELECT id, status FROM projects WHERE id IN (?) AND deleted_at IS NULL", ids)
	if err != nil {
		return out, err
	}
	var rows []struct {
		ID     uint64 `db:"id"`
		Status string `db:"status"`
	}
	if err := r.Select(&rows, query, args...); err != nil {
		return out, err
	}
	for _, row := range rows {
		out[row.ID] = row.Status
	}
	return out, nil
}

// TaskDedupeKeys 读取某日已存在的去重键。
func (r *Repository) TaskDedupeKeys(date string) ([]string, error) {
	var keys []string
	err := r.Select(&keys, "SELECT dedupe_key FROM tasks WHERE task_date = ? AND dedupe_key IS NOT NULL", date)
	return keys, err
}

// TodoCycleTasksByDate 读取某日待处理的周期任务。
func (r *Repository) TodoCycleTasksByDate(date string) ([]entity.Task, error) {
	var out []entity.Task
	err := r.Select(&out, "SELECT * FROM tasks WHERE task_date = ? AND status IN (?, ?) AND kind = ?",
		date, "todo", "doing", "cycle")
	return out, err
}

// TasksForLeaveReassign 读取请假区间内待改派或取消的任务。
func (r *Repository) TasksForLeaveReassign(dates []string, shiftID, userID uint64) ([]entity.Task, error) {
	if len(dates) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(`SELECT * FROM tasks WHERE task_date IN (?) AND shift_id = ?
		AND origin_assignee_id = ? AND status IN (?)`,
		dates, shiftID, userID, []string{"todo", "doing"})
	if err != nil {
		return nil, err
	}
	var tasks []entity.Task
	err = r.Select(&tasks, query, args...)
	return tasks, err
}

// TasksForLeaveRestore 读取销假后需回退的任务。
func (r *Repository) TasksForLeaveRestore(dates []string, shiftID, userID uint64) ([]entity.Task, error) {
	if len(dates) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(`SELECT * FROM tasks WHERE task_date IN (?) AND shift_id = ? AND status IN (?)
		AND (reassigned_from = ? OR (status = ? AND origin_assignee_id = ?))`,
		dates, shiftID, []string{"todo", "doing", "cancelled"}, userID, "cancelled", userID)
	if err != nil {
		return nil, err
	}
	var tasks []entity.Task
	err = r.Select(&tasks, query, args...)
	return tasks, err
}

// RestoreCancelledTaskExec 销假恢复被取消的任务。
func (r *Repository) RestoreCancelledTaskExec(taskID, userID uint64) error {
	_, err := r.Exec(`UPDATE tasks SET status = ?, assignee_id = ?, reassigned_from = NULL,
		cancelled_at = NULL, cancelled_by = NULL, cancel_reason = ? WHERE id = ?`,
		"todo", userID, "", taskID)
	return err
}

// RestoreTaskAssigneeExec 销假恢复任务负责人。
func (r *Repository) RestoreTaskAssigneeExec(taskID, userID uint64) error {
	_, err := r.Exec("UPDATE tasks SET assignee_id = ?, reassigned_from = NULL WHERE id = ?", userID, taskID)
	return err
}

// InsertHandoverExec 记录一次交接（连接版）。
func (r *Repository) InsertHandoverExec(taskID, fromUserID, toUserID uint64, reason string) error {
	_, err := r.Exec(`INSERT INTO task_handovers
		(task_id, from_user_id, to_user_id, reason, operated_by, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		taskID, fromUserID, toUserID, reason, 0, time.Now())
	return err
}

// InsertDirtyRange 登记统计脏区间。
func (r *Repository) InsertDirtyRange(start, end, reason, sourceType string, sourceID *uint64, now time.Time) error {
	_, err := r.Exec(`INSERT INTO stat_dirty_ranges
		(start_date, end_date, reason, source_type, source_id, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		start, end, reason, sourceType, sourceID, now)
	return err
}
