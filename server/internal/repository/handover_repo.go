package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// ---------- 交接记录 ----------

// InsertHandoverTx 事务内新建交接单。
func (r *Repository) InsertHandoverTx(tx *sqlx.Tx, no string, from, to uint64, handoverType, effectiveDate,
	scopesJSON, description string, disabledFrom bool, operator uint64, now time.Time) (uint64, error) {
	return dbx.InsertID(tx, `INSERT INTO handovers
		(handover_no, from_user_id, to_user_id, handover_type, effective_date, scopes, stat_json,
		 description, disabled_from, operated_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		no, from, to, handoverType, effectiveDate, scopesJSON, "",
		description, disabledFrom, operator, now)
}

// InsertHandoverItemTx 事务内记录一条交接明细。
func (r *Repository) InsertHandoverItemTx(tx *sqlx.Tx, handoverID uint64, objectType string,
	objectID, from, to uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`INSERT INTO handover_items
		(handover_id, object_type, object_id, from_user_id, to_user_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`),
		handoverID, objectType, objectID, from, to, now)
	return err
}

// UpdateHandoverStatTx 事务内回写交接数量统计。
func (r *Repository) UpdateHandoverStatTx(tx *sqlx.Tx, handoverID uint64, statJSON string) error {
	_, err := tx.Exec(tx.Rebind("UPDATE handovers SET stat_json = ? WHERE id = ?"), statJSON, handoverID)
	return err
}

// ---------- 任务 ----------

// ListOpenTasksTx 事务内读取人员名下未完成任务。
func (r *Repository) ListOpenTasksTx(tx *sqlx.Tx, userID uint64) ([]entity.Task, error) {
	var tasks []entity.Task
	err := tx.Select(&tasks, tx.Rebind("SELECT * FROM tasks WHERE assignee_id = ? AND status IN (?, ?)"),
		userID, "todo", "doing")
	return tasks, err
}

// TransferTaskTx 事务内转移任务负责人。
func (r *Repository) TransferTaskTx(tx *sqlx.Tx, taskID, from, to uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE tasks SET assignee_id = ?, reassigned_from = ?, updated_at = ? WHERE id = ?"),
		to, from, now, taskID)
	return err
}

// InsertTaskHandoverTx 事务内记录任务转派日志。
func (r *Repository) InsertTaskHandoverTx(tx *sqlx.Tx, taskID, from, to, operator uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind(`INSERT INTO task_handovers
		(task_id, from_user_id, to_user_id, reason, operated_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`),
		taskID, from, to, "人员交接", operator, now)
	return err
}

// ---------- 故障 ----------

// ListOpenIncidentsTx 事务内读取人员名下未闭合故障。
func (r *Repository) ListOpenIncidentsTx(tx *sqlx.Tx, userID uint64) ([]entity.Incident, error) {
	var incidents []entity.Incident
	err := tx.Select(&incidents, tx.Rebind("SELECT * FROM incidents WHERE owner_id = ? AND status <> ?"),
		userID, "closed")
	return incidents, err
}

// TransferIncidentTx 事务内转移故障处理人。
func (r *Repository) TransferIncidentTx(tx *sqlx.Tx, incidentID, to uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE incidents SET owner_id = ?, updated_at = ? WHERE id = ?"),
		to, now, incidentID)
	return err
}

// ---------- 项目 ----------

// ListOwnedProjectsTx 事务内读取人员负责的未结项项目。
func (r *Repository) ListOwnedProjectsTx(tx *sqlx.Tx, userID uint64) ([]entity.Project, error) {
	var projects []entity.Project
	err := tx.Select(&projects, tx.Rebind(
		"SELECT * FROM projects WHERE owner_id = ? AND status <> ? AND deleted_at IS NULL"), userID, "done")
	return projects, err
}

// ExistingProjectMembersTx 事务内一次 IN 查询取回项目成员关系（读取 projects.member_ids）。
func (r *Repository) ExistingProjectMembersTx(tx *sqlx.Tx, userID uint64, projectIDs []uint64) (map[uint64]bool, error) {
	out := map[uint64]bool{}
	if len(projectIDs) == 0 {
		return out, nil
	}
	sqlText, args, err := sqlx.In("SELECT id, member_ids FROM projects WHERE id IN (?) AND deleted_at IS NULL", projectIDs)
	if err != nil {
		return out, err
	}
	var rows []struct {
		ID        uint64        `db:"id"`
		MemberIDs entity.IDList `db:"member_ids"`
	}
	if err := tx.Select(&rows, tx.Rebind(sqlText), args...); err != nil {
		return out, err
	}
	for _, row := range rows {
		if row.MemberIDs.Contains(userID) {
			out[row.ID] = true
		}
	}
	return out, nil
}

// TransferProjectTx 事务内转移项目负责人。
func (r *Repository) TransferProjectTx(tx *sqlx.Tx, projectID, to, operator uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE projects SET owner_id = ?, updated_by = ?, updated_at = ? WHERE id = ?"),
		to, operator, now, projectID)
	return err
}

// AddProjectMemberTx 事务内把人员补充到项目成员（已存在则跳过）。
func (r *Repository) AddProjectMemberTx(tx *sqlx.Tx, projectID, userID uint64) error {
	var proj entity.Project
	if err := tx.Get(&proj, tx.Rebind("SELECT * FROM projects WHERE id = ? AND deleted_at IS NULL"), projectID); err != nil {
		return err
	}
	if proj.MemberIDs.Contains(userID) {
		return nil
	}
	members := append(append(entity.IDList{}, proj.MemberIDs...), userID)
	_, err := tx.Exec(tx.Rebind("UPDATE projects SET member_ids = ? WHERE id = ?"), members, projectID)
	return err
}

// ---------- 排班 ----------

// ListActivePlansTx 事务内读取人员在生效日期仍启用的排班计划（按成员匹配）。
func (r *Repository) ListActivePlansTx(tx *sqlx.Tx, userID uint64, effectiveDate string) ([]entity.SchedulePlan, error) {
	var plans []entity.SchedulePlan
	err := tx.Select(&plans, tx.Rebind(`SELECT * FROM schedule_plans
		WHERE enabled = ? AND (end_date = '' OR end_date >= ?) AND deleted_at IS NULL`),
		true, effectiveDate)
	if err != nil {
		return nil, err
	}
	out := make([]entity.SchedulePlan, 0, len(plans))
	for _, p := range plans {
		for _, id := range p.MemberIDs() {
			if id == userID {
				out = append(out, p)
				break
			}
		}
	}
	return out, nil
}

// TransferPlanTx 事务内把排班计划中的成员 from 替换为 to。
func (r *Repository) TransferPlanTx(tx *sqlx.Tx, planID, from, to, operator uint64, now time.Time) error {
	plan, err := r.PlanByIDTx(tx, planID)
	if err != nil {
		return err
	}
	next := make([]uint64, 0, len(plan.MemberIDs())+1)
	for _, id := range plan.MemberIDs() {
		if id == from || id == to {
			continue
		}
		next = append(next, id)
	}
	next = append(next, to)
	_, err = tx.Exec(tx.Rebind("UPDATE schedule_plans SET user_ids = ?, updated_by = ?, updated_at = ? WHERE id = ?"),
		idsJSON(next), operator, now, planID)
	return err
}

// DisableUserPlans 把人员从排班计划成员中移除；成员清空后自动停用该计划。
func (r *Repository) DisableUserPlans(userID uint64, now time.Time) error {
	var plans []entity.SchedulePlan
	if err := r.Select(&plans, "SELECT * FROM schedule_plans WHERE enabled = ? AND deleted_at IS NULL", true); err != nil {
		return err
	}
	for _, p := range plans {
		next := make([]uint64, 0, len(p.MemberIDs()))
		for _, id := range p.MemberIDs() {
			if id != userID {
				next = append(next, id)
			}
		}
		if len(next) == len(p.MemberIDs()) {
			continue
		}
		if _, err := r.Exec(r.DB.Rebind("UPDATE schedule_plans SET user_ids = ?, enabled = ?, updated_at = ? WHERE id = ?"),
			idsJSON(next), len(next) > 0, now, p.ID); err != nil {
			return err
		}
	}
	return nil
}

// ---------- 改进 ----------

// ListOpenImprovementsTx 事务内读取人员相关未结改进项。
func (r *Repository) ListOpenImprovementsTx(tx *sqlx.Tx, userID uint64) ([]entity.Improvement, error) {
	var imps []entity.Improvement
	err := tx.Select(&imps, tx.Rebind(`SELECT * FROM improvements
		WHERE (submitted_by = ? OR owner_id = ?) AND status NOT IN (?, ?) AND deleted_at IS NULL`),
		userID, userID, "closed", "rejected")
	return imps, err
}

// TransferImprovementTx 事务内转移改进项负责人。
func (r *Repository) TransferImprovementTx(tx *sqlx.Tx, improvementID, to uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE improvements SET owner_id = ?, updated_at = ? WHERE id = ?"),
		to, now, improvementID)
	return err
}

// ---------- 人员 ----------

// DisableUserTx 事务内停用人员账号。
func (r *Repository) DisableUserTx(tx *sqlx.Tx, userID uint64, now time.Time) error {
	_, err := tx.Exec(tx.Rebind("UPDATE sys_user SET status = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL"),
		"disabled", now, userID)
	return err
}
