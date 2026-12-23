package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type TaskService struct {
	base
	Sched *ScheduleService
}

func NewTaskService(repo *repository.Repository) *TaskService {
	return &TaskService{base: base{repo: repo}}
}

type (
	TaskProgress  = dto.TaskProgress
	TaskRow       = dto.TaskRow
	TaskItemRow   = dto.TaskItemRow
	TaskDetail    = dto.TaskDetail
	TaskQuery     = dto.TaskQuery
	ItemInput     = dto.ItemInput
	PlanTaskInput = dto.PlanTaskInput
)

const (
	TaskCategoryInspection = "inspection"
	TaskCategoryOperation  = "operation"
)

// List 读取任务列表（供项目等模块内部复用）。
func (s *TaskService) List(in TaskQuery) []TaskRow {
	return query.New(s.repo).List(in)
}

// DashboardMine 取今日我的任务列表与未完成数量。
func (s *TaskService) DashboardMine(p principal.Principal, date string, size int) ([]TaskRow, int64) {
	return query.New(s.repo).DashboardMine(p, date, size)
}

// ---------- 执行 ----------

// canOperateTask 判断用户能否操作任务：主责任人、执行对象或管理角色。
func canOperateTask(t entity.Task, p principal.Principal) bool {
	return p.IsManager() || t.AssigneeID == p.UserID || t.ExecutorIDs.Contains(p.UserID)
}

func (s *TaskService) UpdateItem(p principal.Principal, taskID uint64, in ItemInput) error {
	t, err := s.repo.TaskByID(taskID)
	if err != nil {
		return apperr.NotFound("任务不存在")
	}
	if t.Status == "done" || t.Status == "cancelled" {
		return apperr.Conflict("任务已结束，无法继续填写")
	}
	if !canOperateTask(t, p) {
		return apperr.Forbidden("只有任务执行对象可以填写检查项")
	}
	operation := t.Category == TaskCategoryOperation
	if operation {
		return apperr.Rule("操作类任务请填写整段执行结果并直接关单")
	}
	itemID := parseID(in.ItemID)
	item, err := s.repo.TaskItemByID(itemID)
	if err != nil || item.TaskID != taskID {
		return apperr.NotFound("检查项不存在")
	}
	if in.Version > 0 && item.Version != in.Version {
		return apperr.VersionConflict("检查项已被他人更新，请刷新后重试")
	}
	if item.IncidentID != nil && !in.Abnormal {
		return apperr.Rule("该检查项已转为故障单，不能改回正常")
	}
	result := in.Result
	if result == "" {
		if in.Abnormal {
			result = "异常"
		} else {
			result = "正常"
		}
	}
	now := time.Now()
	n, err := s.repo.UpdateTaskItemExec(itemID, item.Version, in.Abnormal, result, now)
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.VersionConflict("检查项已被他人更新，请刷新后重试")
	}
	if err := s.recalc(taskID, p); err != nil {
		return err
	}
	s.audit(p, "task.item.update", "task_item", uintToString(itemID), in)
	return nil
}

// ResetItem 撤销已提交的检查项（未关联故障单），恢复为未检查状态；需重新提交才能生效。
func (s *TaskService) ResetItem(p principal.Principal, taskID, itemID uint64) error {
	t, err := s.repo.TaskByID(taskID)
	if err != nil {
		return apperr.NotFound("任务不存在")
	}
	if t.Status == "done" || t.Status == "cancelled" {
		return apperr.Conflict("任务已结束，无法撤销")
	}
	if t.Category == TaskCategoryOperation {
		return apperr.Rule("操作类任务不支持逐项撤销")
	}
	if !canOperateTask(t, p) {
		return apperr.Forbidden("只有任务执行对象可以撤销检查项")
	}
	item, err := s.repo.TaskItemByID(itemID)
	if err != nil || item.TaskID != taskID {
		return apperr.NotFound("检查项不存在")
	}
	if !item.Done {
		return apperr.Rule("该检查项尚未提交")
	}
	if item.IncidentID != nil {
		return apperr.Rule("该检查项已关联故障单，请先取消异常")
	}
	if err := s.repo.ResetTaskItemExec(itemID, time.Now()); err != nil {
		return err
	}
	if err := s.recalc(taskID, p); err != nil {
		return err
	}
	s.audit(p, "task.item.reset", "task_item", uintToString(itemID), nil)
	return nil
}

// UnlinkIncident 取消检查项的异常标记，同时删除关联的故障单及其处置记录。
func (s *TaskService) UnlinkIncident(p principal.Principal, taskID, itemID uint64) error {
	t, err := s.repo.TaskByID(taskID)
	if err != nil {
		return apperr.NotFound("任务不存在")
	}
	if !canOperateTask(t, p) {
		return apperr.Forbidden("只有任务执行对象可以处理检查项")
	}
	if t.Status == "done" || t.Status == "cancelled" {
		return apperr.Conflict("任务已结束，无法修改")
	}
	item, err := s.repo.TaskItemByID(itemID)
	if err != nil || item.TaskID != taskID {
		return apperr.NotFound("检查项不存在")
	}
	if item.IncidentID == nil {
		return apperr.Conflict("该检查项未关联故障单")
	}
	incidentID := *item.IncidentID
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if err := s.repo.UnlinkIncidentTx(tx, itemID); err != nil {
			return err
		}
		return s.repo.DeleteIncidentTx(tx, incidentID)
	})
	if err != nil {
		return err
	}
	if err := s.recalc(taskID, p); err != nil {
		return err
	}
	s.audit(p, "task.item.unlink_incident", "task_item", uintToString(itemID), map[string]int{"incident": int(incidentID)})
	return nil
}

func (s *TaskService) recalc(taskID uint64, p principal.Principal) error {
	items, _ := s.repo.TaskItemsByTaskID(taskID)
	total, done, reqTotal, reqDone, abnormal := len(items), 0, 0, 0, 0
	for _, it := range items {
		if it.Done {
			done++
		}
		if it.Required {
			reqTotal++
			if it.Done {
				reqDone++
			}
		}
		if it.Abnormal {
			abnormal++
		}
	}
	status := "todo"
	if done > 0 && done < total {
		status = "doing"
	}
	if total > 0 && done == total {
		status = "doing"
	}
	return s.repo.RecalcTaskExec(taskID, total, done, reqTotal, reqDone, abnormal, status, p.UserID)
}

func (s *TaskService) Complete(p principal.Principal, taskID uint64, operationResult string) error {
	t, err := s.repo.TaskByID(taskID)
	if err != nil {
		return apperr.NotFound("任务不存在")
	}
	if t.Status == "done" {
		return apperr.Conflict("任务已完成")
	}
	if t.Status == "cancelled" {
		return apperr.Conflict("任务已取消，无法完成")
	}
	if !canOperateTask(t, p) {
		return apperr.Forbidden("只有任务执行对象可以完成任务")
	}
	now := time.Now()
	if t.Category == TaskCategoryOperation {
		operationResult = strings.TrimSpace(operationResult)
		if operationResult == "" {
			return apperr.BadRequest("请填写执行结果")
		}
		if err := s.repo.CompleteOperationTaskExec(taskID, operationResult, p.UserID, now); err != nil {
			return err
		}
	} else {
		items, _ := s.repo.TaskItemsByTaskID(taskID)
		for _, it := range items {
			if it.Required && !it.Done {
				return apperr.Rulef("必填检查项「%s」尚未完成", it.Title)
			}
			if it.Done && it.Abnormal && it.IncidentID == nil {
				return apperr.Rulef("检查项「%s」已标记异常，请先转故障单", it.Title)
			}
		}
		if err := s.repo.CompleteTaskExec(taskID, p.UserID, now); err != nil {
			return err
		}
	}
	s.audit(p, "task.complete", "task", uintToString(taskID), nil)
	s.registerDirty(t.TaskDate, t.TaskDate, "task_complete", "task", &t.ID)
	return nil
}

func (s *TaskService) Cancel(p principal.Principal, taskID uint64, reason string) error {
	t, err := s.repo.TaskByID(taskID)
	if err != nil {
		return apperr.NotFound("任务不存在")
	}
	if t.Status == "done" {
		return apperr.Rule("已完成的任务不能取消")
	}
	if t.Status == "cancelled" {
		return apperr.Conflict("任务已取消")
	}
	if !canOperateTask(t, p) {
		return apperr.Forbidden("只有任务执行对象可以取消任务")
	}
	if strings.TrimSpace(reason) == "" {
		return apperr.BadRequest("请填写取消原因")
	}
	now := time.Now()
	// 释放去重键，保证补生成可再次创建（Q03 口径）
	if err := s.repo.CancelTaskExec(taskID, p.UserID, reason, now); err != nil {
		return err
	}
	s.audit(p, "task.cancel", "task", uintToString(taskID), map[string]string{"reason": reason})
	s.registerDirty(t.TaskDate, t.TaskDate, "task_cancel", "task", &t.ID)
	return nil
}

func (s *TaskService) Handover(p principal.Principal, taskID uint64, toUserID uint64, reason string) error {
	t, err := s.repo.TaskByID(taskID)
	if err != nil {
		return apperr.NotFound("任务不存在")
	}
	if t.Status == "done" || t.Status == "cancelled" {
		return apperr.Conflict("任务已结束，无法转派")
	}
	if !canOperateTask(t, p) {
		return apperr.Forbidden("只有任务执行对象可以转派任务")
	}
	if toUserID == 0 || toUserID == t.AssigneeID {
		return apperr.BadRequest("接单人不能为空且不能是本任务当前负责人")
	}
	to, err := s.repo.FindUserByID(toUserID)
	if err != nil || to.Status != "active" {
		return apperr.BadRequest("接单人不存在或已停用")
	}
	if strings.TrimSpace(reason) == "" {
		return apperr.BadRequest("请填写转派原因")
	}
	from := t.AssigneeID
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		return s.repo.HandoverTx(tx, taskID, from, toUserID, p.UserID, reason)
	})
	if err != nil {
		return err
	}
	s.audit(p, "task.handover", "task", uintToString(taskID), map[string]interface{}{"to": toUserID, "reason": reason})
	return nil
}

// ---------- 计划任务 ----------

func (s *TaskService) CreatePlan(p principal.Principal, in PlanTaskInput) (uint64, error) {
	if strings.TrimSpace(in.Title) == "" {
		return 0, apperr.BadRequest("任务标题不能为空")
	}
	category := in.Category
	if category == "" {
		category = TaskCategoryInspection
	}
	if category != TaskCategoryInspection && category != TaskCategoryOperation {
		return 0, apperr.BadRequest("任务类别不合法")
	}
	if category != TaskCategoryOperation {
		in.OperationProcess = ""
	}
	if in.TaskDate == "" {
		in.TaskDate = dateutil.Today()
	}
	if in.TaskDate < dateutil.Today() {
		return 0, apperr.BadRequest("计划日期不得早于今天")
	}
	// 主管/管理员可任意指定执行人；值班员可新建任务，责任人固定为本人
	var assignee uint64
	var executors entity.IDList
	if p.IsManager() {
		if strings.TrimSpace(in.AssigneeID) == "onduty" {
			// 当班人模式：执行对象 = 计划日期当天全部当班人（与周期模板当班人模式一致）
			proj, _ := s.Sched.projectionFor(in.TaskDate)
			seen := map[uint64]bool{}
			for _, e := range proj {
				if e.Status == "normal" && !seen[e.UserID] {
					seen[e.UserID] = true
					executors = append(executors, e.UserID)
				}
			}
			if len(executors) == 0 {
				return 0, apperr.BadRequest("计划日期当天没有当班人")
			}
			assignee = executors[0]
		} else {
			assignee = parseID(in.AssigneeID)
			if assignee == 0 {
				return 0, apperr.BadRequest("请选择执行人")
			}
			u, err := s.repo.FindUserByID(assignee)
			if err != nil || u.Status != "active" {
				return 0, apperr.BadRequest("执行人不存在或已停用")
			}
			executors = entity.IDList{assignee}
		}
	} else {
		assignee = p.UserID
		executors = entity.IDList{assignee}
	}
	projID := parseID(in.ProjectID)
	if projID > 0 {
		proj, err := s.repo.ProjectByID(projID)
		if err != nil {
			return 0, apperr.BadRequest("项目不存在")
		}
		if proj.Status == "done" {
			return 0, apperr.Rule("项目已结项，禁止新建任务")
		}
	}
	items := in.Items
	if category == TaskCategoryOperation {
		// 操作类只有任务级执行结果，不创建逐项检查/执行记录。
		items = nil
	} else if len(items) == 0 {
		items = []string{"现场检查并记录结果"}
	}
	var projPtr *uint64
	if projID > 0 {
		projPtr = &projID
	}
	var shiftPtr *uint64
	if sid := parseID(in.ShiftID); sid > 0 {
		shiftPtr = &sid
	}
	now := time.Now()
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		no, err := nextNo(tx, "task", strings.ReplaceAll(in.TaskDate, "-", ""), "XJ", 2)
		if err != nil {
			return err
		}
		taskID, err := s.repo.InsertTaskTx(tx, repository.TaskInsert{
			TaskNo: no, Kind: "plan", Category: category, Title: in.Title, ProjectID: projPtr, EnvCode: in.EnvCode,
			ShiftID: shiftPtr, TaskDate: in.TaskDate, TaskTime: in.TaskTime,
			AssigneeID: assignee, OriginAssigneeID: assignee, ExecutorIDs: executors,
			Status: "todo", Description: in.Description, OperationProcess: in.OperationProcess,
			ItemTotal: len(items), RequiredTotal: len(items), Now: now,
			CreatedBy: p.UserID, UpdatedBy: p.UserID,
		})
		if err != nil {
			return err
		}
		if category != TaskCategoryOperation {
			if err := s.repo.InsertPlanItemsTx(tx, taskID, items, now); err != nil {
				return err
			}
		}
		id = taskID
		return s.auditTx(tx, p, "task.create", "task", uintToString(id), in)
	})
	if err != nil {
		return 0, err
	}
	s.markStatDirty(in.TaskDate, in.TaskDate, "plan_task_create", "task", id)
	return id, nil
}

// ---------- 生成与同步 ----------

func (s *TaskService) pickAssignee(date string, shiftID uint64) uint64 {
	proj, _ := s.Sched.projectionFor(date)
	for _, e := range proj {
		if e.ShiftID == shiftID && e.Status == "normal" {
			return e.UserID
		}
	}
	return 0
}

// genConfig 缓存生成任务所需的模板、模板检查项、班次与项目状态，避免逐条查库。
type genConfig struct {
	templates  []entity.InspectionTemplate
	items      map[uint64][]entity.TemplateItem
	shifts     map[uint64]entity.Shift
	ordered    []entity.Shift
	projStatus map[uint64]string
}

// loadGenConfig 一次性加载生成任务所需的基础数据，供批量生成复用。
func (s *TaskService) loadGenConfig() (*genConfig, error) {
	templates, err := s.repo.ActiveTemplates()
	if err != nil {
		return nil, err
	}
	cfg := &genConfig{templates: templates, items: map[uint64][]entity.TemplateItem{},
		shifts: s.repo.ShiftMap(), projStatus: map[uint64]string{}}
	for _, sh := range cfg.shifts {
		cfg.ordered = append(cfg.ordered, sh)
	}
	sortShifts(cfg.ordered)
	if len(templates) == 0 {
		return cfg, nil
	}
	tplIDs := make([]uint64, 0, len(templates))
	projIDs := make([]uint64, 0, len(templates))
	for _, tpl := range templates {
		tplIDs = append(tplIDs, tpl.ID)
		if tpl.ProjectID != nil {
			projIDs = append(projIDs, *tpl.ProjectID)
		}
	}
	if items, err := s.repo.TemplateItemsByTemplateIDs(tplIDs); err == nil {
		for _, it := range items {
			cfg.items[it.TemplateID] = append(cfg.items[it.TemplateID], it)
		}
	}
	if ps, err := s.repo.ProjectStatuses(projIDs); err == nil {
		cfg.projStatus = ps
	}
	return cfg, nil
}

// GenerateForDate 生成某业务日期的巡检任务与周期计划任务，按 dedupe_key 幂等。
func (s *TaskService) GenerateForDate(date string) (int, error) {
	cfg, err := s.loadGenConfig()
	if err != nil {
		return 0, err
	}
	proj, _ := s.Sched.projectionFor(date)
	created, err := s.generateDate(cfg, date, proj)
	if err != nil {
		return created, err
	}
	planCreated, err := s.generatePlanDate(date)
	if err != nil {
		return created, err
	}
	created += planCreated
	if created > 0 && date < dateutil.Today() {
		// 补跑历史日期会改变应收任务数，需重算对应日期的统计
		s.markStatDirty(date, date, "task_generate", "task", 0)
	}
	return created, nil
}

// templateShiftTargets 返回模板适用班次（按开始时间排序）；未选择 = 全部班次。
func templateShiftTargets(ordered []entity.Shift, ids entity.IDList) []entity.Shift {
	if len(ids) == 0 {
		return ordered
	}
	out := make([]entity.Shift, 0, len(ids))
	for _, sh := range ordered {
		if ids.Contains(sh.ID) {
			out = append(out, sh)
		}
	}
	return out
}

// templateExecutors 返回模板在班次上的任务执行对象：指定责任人优先，否则当班人共担。
func templateExecutors(tpl entity.InspectionTemplate, onDuty []uint64) []uint64 {
	if len(tpl.OwnerIDs) > 0 {
		return tpl.OwnerIDs
	}
	return onDuty
}

func (s *TaskService) generateDate(cfg *genConfig, date string, proj []projEntry) (int, error) {
	// onDutyUsers 返回某班次当天全部在班人员，任务只生成一条，执行对象为全部当班人。
	onDutyUsers := func(shiftID uint64) []uint64 {
		var users []uint64
		for _, e := range proj {
			if e.ShiftID == shiftID && e.Status == "normal" {
				users = append(users, e.UserID)
			}
		}
		return users
	}
	// 当天已存在的去重键一次取出，循环内不再查库。
	existing := map[string]bool{}
	if keys, err := s.repo.TaskDedupeKeys(date); err == nil {
		for _, k := range keys {
			existing[k] = true
		}
	}
	created := 0
	weekday := dateutil.Weekday(date)
	for _, tpl := range cfg.templates {
		if tpl.ProjectID != nil && cfg.projStatus[*tpl.ProjectID] == "done" {
			continue
		}
		items := cfg.items[tpl.ID]
		switch tpl.Freq {
		case "shift", "day":
			// 适用班次（可多选，空 = 全部班次）每个班次生成一条任务，
			// 执行对象 = 指定责任人（多个）或该班次全部当班人
			for _, sh := range templateShiftTargets(cfg.ordered, tpl.ShiftIDs) {
				users := onDutyUsers(sh.ID)
				executors := templateExecutors(tpl, users)
				if len(executors) == 0 {
					continue
				}
				n, err := s.createGenerated(tpl, items, date, &sh.ID, sh.StartTime, executors[0], executors, existing)
				if err != nil {
					return created, err
				}
				created += n
			}
		case "week":
			if weekday != 1 || len(tpl.OwnerIDs) == 0 {
				continue
			}
			n, err := s.createGenerated(tpl, items, date, nil, "09:00", tpl.OwnerIDs[0], tpl.OwnerIDs, existing)
			if err != nil {
				return created, err
			}
			created += n
		case "month":
			if date != dateutil.MonthStart(date) || len(tpl.OwnerIDs) == 0 {
				continue
			}
			n, err := s.createGenerated(tpl, items, date, nil, "09:00", tpl.OwnerIDs[0], tpl.OwnerIDs, existing)
			if err != nil {
				return created, err
			}
			created += n
		}
	}
	return created, nil
}

func sortShifts(shifts []entity.Shift) {
	for i := 1; i < len(shifts); i++ {
		for j := i; j > 0 && shifts[j].StartTime < shifts[j-1].StartTime; j-- {
			shifts[j], shifts[j-1] = shifts[j-1], shifts[j]
		}
	}
}

func (s *TaskService) createGenerated(tpl entity.InspectionTemplate, items []entity.TemplateItem, date string, shiftID *uint64, taskTime string, assignee uint64, executors []uint64, existing map[string]bool) (int, error) {
	if assignee == 0 {
		return 0, nil
	}
	shiftKey := "0"
	if shiftID != nil {
		shiftKey = uintToString(*shiftID)
	}
	key := fmt.Sprintf("tpl:%d|%s|%s|%d", tpl.ID, date, shiftKey, assignee)
	if existing[key] {
		return 0, nil
	}
	if len(items) == 0 {
		return 0, nil
	}
	if len(executors) == 0 {
		executors = []uint64{assignee}
	}
	now := time.Now()
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		no, err := nextNo(tx, "task", strings.ReplaceAll(date, "-", ""), "XJ", 2)
		if err != nil {
			return err
		}
		taskID, err := s.repo.InsertTaskTx(tx, repository.TaskInsert{
			TaskNo: no, Kind: "cycle", Category: TaskCategoryInspection, Title: tpl.Name, TemplateID: &tpl.ID, ProjectID: tpl.ProjectID,
			EnvCode: tpl.EnvCode, ShiftID: shiftID, TaskDate: date, TaskTime: taskTime,
			AssigneeID: assignee, OriginAssigneeID: assignee, ExecutorIDs: entity.IDList(executors),
			Status:    "todo",
			ItemTotal: len(items), RequiredTotal: countRequired(items), DedupeKey: &key, Now: now,
		})
		if err != nil {
			return err
		}
		return s.repo.InsertGeneratedItemsTx(tx, taskID, items, now)
	})
	if err != nil {
		// 唯一键冲突说明已生成过，按幂等跳过。
		if dbx.IsDuplicate(err) {
			return 0, nil
		}
		return 0, err
	}
	existing[key] = true
	return 1, nil
}

// genSlot 是模板在某个业务日期应生成的任务槽位。
type genSlot struct {
	shiftID   *uint64
	taskTime  string
	assignee  uint64
	executors []uint64
}

// templateSlotsFor 计算某模板在某日的应生成槽位，与 generateDate 的生成逻辑保持一致。
func (s *TaskService) templateSlotsFor(tpl entity.InspectionTemplate, items []entity.TemplateItem, date string, proj []projEntry) []genSlot {
	if !tpl.Active || len(items) == 0 {
		return nil
	}
	// onDutyUsers 返回某班次当天全部在班人员。
	onDutyUsers := func(shiftID uint64) []uint64 {
		var users []uint64
		for _, e := range proj {
			if e.ShiftID == shiftID && e.Status == "normal" {
				users = append(users, e.UserID)
			}
		}
		return users
	}
	shifts := s.repo.ShiftMap()
	ordered := make([]entity.Shift, 0, len(shifts))
	for _, sh := range shifts {
		ordered = append(ordered, sh)
	}
	sortShifts(ordered)
	weekday := dateutil.Weekday(date)
	var slots []genSlot
	switch tpl.Freq {
	case "shift", "day":
		// 适用班次（可多选，空 = 全部班次）每个班次一个槽位，
		// 执行对象 = 指定责任人（多个）或该班次全部当班人
		for _, sh := range templateShiftTargets(ordered, tpl.ShiftIDs) {
			users := onDutyUsers(sh.ID)
			executors := templateExecutors(tpl, users)
			if len(executors) == 0 {
				continue
			}
			slots = append(slots, genSlot{shiftID: &sh.ID, taskTime: sh.StartTime, assignee: executors[0], executors: executors})
		}
	case "week":
		if weekday == 1 && len(tpl.OwnerIDs) > 0 {
			slots = append(slots, genSlot{taskTime: "09:00", assignee: tpl.OwnerIDs[0], executors: tpl.OwnerIDs})
		}
	case "month":
		if date == dateutil.MonthStart(date) && len(tpl.OwnerIDs) > 0 {
			slots = append(slots, genSlot{taskTime: "09:00", assignee: tpl.OwnerIDs[0], executors: tpl.OwnerIDs})
		}
	}
	return slots
}

// SyncTemplateToday 模板修改后立即生效今日任务：
// 未开始（todo）的生成任务按最新模板原位刷新；不再需要的槽位自动取消（释放去重键）；
// 缺失的槽位幂等补生成。已开始/已完成的任务保持不动，避免篡改执行记录，也不会产生重复任务。
func (s *TaskService) SyncTemplateToday(tplID uint64) error {
	today := dateutil.Today()
	tpl, err := s.repo.TemplateByID(tplID)
	if err != nil {
		return err
	}
	items, err := s.repo.TemplateItemsByTemplateID(tplID)
	if err != nil {
		return err
	}
	proj, _ := s.Sched.projectionFor(today)
	slots := s.templateSlotsFor(tpl, items, today, proj)
	slotKey := func(shiftID *uint64, assignee uint64) string {
		k := "0"
		if shiftID != nil {
			k = uintToString(*shiftID)
		}
		return fmt.Sprintf("%s|%d", k, assignee)
	}
	desired := map[string]genSlot{}
	for _, sl := range slots {
		desired[slotKey(sl.shiftID, sl.assignee)] = sl
	}
	tasks, err := s.repo.TasksByTemplateDate(tplID, today)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, t := range tasks {
		// 已开始/已完成/已取消的任务不改动；已人工转派的任务不自动取消
		if t.Status != "todo" || t.ReassignedFrom != nil {
			continue
		}
		sl, ok := desired[slotKey(t.ShiftID, t.AssigneeID)]
		if !ok {
			if err := s.repo.CancelTaskExec(t.ID, 0, "模板已修改，该任务不再需要", now); err != nil {
				return err
			}
			continue
		}
		err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
			if err := s.repo.UpdateGeneratedTaskTx(tx, t.ID, tpl.Name, tpl.EnvCode, sl.taskTime,
				len(items), countRequired(items), entity.IDList(sl.executors), now); err != nil {
				return err
			}
			if err := s.repo.DeleteGeneratedItemsTx(tx, t.ID); err != nil {
				return err
			}
			return s.repo.InsertGeneratedItemsTx(tx, t.ID, items, now)
		})
		if err != nil {
			return err
		}
	}
	// 缺失的槽位按最新模板补齐（生成按 dedupe_key 幂等，不会重复）
	_, err = s.GenerateForDate(today)
	return err
}

func countRequired(items []entity.TemplateItem) int {
	n := 0
	for _, it := range items {
		if it.Required {
			n++
		}
	}
	return n
}

// GenerateWindow 生成一段日期内的任务，用于启动补偿与手动重建。
func (s *TaskService) GenerateWindow(start, end string) (int, error) {
	cfg, err := s.loadGenConfig()
	if err != nil {
		return 0, err
	}
	// 区间排班投影一次算完，避免按天重复查库
	projByDay, _ := s.Sched.projectionRange(start, end)
	total := 0
	for _, d := range dateutil.DaysBetween(start, end) {
		n, err := s.generateDate(cfg, d, projByDay[d])
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

// SyncDutyDate 按当班记录同步某日未完成任务的负责人：顶班改派；
// 任务与当班解耦，不会因当班空缺自动取消（取消仅允许显式操作）。
func (s *TaskService) SyncDutyDate(date string) (int, error) {
	tasks, err := s.repo.TodoCycleTasksByDate(date)
	if err != nil {
		return 0, err
	}
	if len(tasks) == 0 {
		return 0, nil
	}
	type dk struct {
		shift uint64
		user  uint64
	}
	actual := map[dk]struct {
		user   uint64
		status string
	}{}
	if date <= dateutil.Today() {
		entries, _ := s.repo.EntriesByDate(date)
		for _, e := range entries {
			actual[dk{e.ShiftID, e.PlannedUserID}] = struct {
				user   uint64
				status string
			}{e.UserID, e.Status}
		}
	} else {
		proj, _ := s.Sched.projectionFor(date)
		for _, e := range proj {
			actual[dk{e.ShiftID, e.UserID}] = struct {
				user   uint64
				status string
			}{e.UserID, e.Status}
		}
	}
	changed := 0
	now := time.Now()
	for _, t := range tasks {
		if t.ShiftID == nil {
			continue
		}
		// 该班次当日全部实际当班人（任务只生成一条，执行对象始终与当班保持一致）
		var executors entity.IDList
		for k, act := range actual {
			if k.shift == *t.ShiftID && act.status == "normal" && act.user != 0 {
				executors = append(executors, act.user)
			}
		}
		executorsChanged := len(executors) > 0 && !executors.Equal(t.ExecutorIDs)
		key := dk{*t.ShiftID, t.OriginAssigneeID}
		act, ok := actual[key]
		// 任务与当班解耦：原负责人不在班时保持原状，不再自动取消（取消仅允许显式操作）
		reassignTo := uint64(0)
		if ok && act.status == "normal" && act.user != 0 && t.Status == "todo" && t.AssigneeID != act.user {
			reassignTo = act.user
		}
		if reassignTo == 0 && !executorsChanged {
			continue
		}
		err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
			if reassignTo != 0 {
				// 改派后执行对象 = 该班次当日全部实际当班人
				return s.repo.AutoReassignTx(tx, t.ID, t.AssigneeID, reassignTo, "当班调整自动改派", executors)
			}
			return s.repo.UpdateTaskExecutorsExec(t.ID, executors, now)
		})
		if err != nil {
			return changed, err
		}
		changed++
	}
	if changed > 0 {
		s.audit(principal.Principal{Name: "系统"}, "task.sync_duty", "task", date, map[string]int{"changed": changed})
	}
	return changed, nil
}

// ReassignByLeave 请假审批通过后将任务改派给顶班人；无人顶班时保持原负责人，不自动取消。
func (s *TaskService) ReassignByLeave(l entity.LeaveRequest, backups map[string]uint64, dates []string) (int, error) {
	moved := 0
	if len(dates) == 0 {
		return 0, nil
	}
	// 一次取出区间内所有待处理任务，避免按天循环查库
	tasks, err := s.repo.TasksForLeaveReassign(dates, l.ShiftID, l.UserID)
	if err != nil {
		return 0, err
	}
	for _, t := range tasks {
		if bu, ok := backups[t.TaskDate]; ok && bu > 0 {
			// 执行对象同步：请假人移出、顶班人移入
			exec := entity.IDList{bu}
			if len(t.ExecutorIDs) > 1 {
				exec = make(entity.IDList, 0, len(t.ExecutorIDs))
				for _, id := range t.ExecutorIDs {
					if id == l.UserID {
						exec = append(exec, bu)
					} else {
						exec = append(exec, id)
					}
				}
			}
			err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
				return s.repo.AutoReassignTx(tx, t.ID, l.UserID, bu, "请假顶班自动改派", exec)
			})
			if err != nil {
				return moved, err
			}
			moved++
		}
	}
	if moved > 0 {
		s.audit(principal.Principal{Name: "系统"}, "task.leave_sync", "leave", uintToString(l.ID),
			map[string]int{"moved": moved})
	}
	return moved, nil
}

// RestoreByLeave 销假后回退任务。
func (s *TaskService) RestoreByLeave(l entity.LeaveRequest, dates []string) error {
	restored := 0
	if len(dates) == 0 {
		return nil
	}
	// 一次取出区间内需回退的任务，避免按天循环查库
	tasks, err := s.repo.TasksForLeaveRestore(dates, l.ShiftID, l.UserID)
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if t.Status == "cancelled" {
			if !strings.Contains(t.CancelReason, "请假") {
				continue
			}
			if err := s.repo.RestoreCancelledTaskExec(t.ID, l.UserID); err != nil {
				return err
			}
			restored++
			continue
		}
		if err := s.repo.RestoreTaskAssigneeExec(t.ID, l.UserID); err != nil {
			return err
		}
		_ = s.repo.InsertHandoverExec(t.ID, t.AssigneeID, l.UserID, "销假回退任务")
		restored++
	}
	if restored > 0 {
		s.audit(principal.Principal{Name: "系统"}, "task.leave_restore", "leave", uintToString(l.ID), map[string]int{"restored": restored})
	}
	return nil
}

func (s *TaskService) registerDirty(start, end, reason, sourceType string, sourceID *uint64) {
	if start == "" {
		return
	}
	_ = s.repo.InsertDirtyRange(start, end, reason, sourceType, sourceID, time.Now())
}

// ---------- 周期性计划任务模板 ----------

// SavePlanTemplate 新建或更新周期计划模板：所有登录用户可新建，编辑仍仅限主管/管理员。
// 保存后若当天命中规则则幂等补生成今日实例。
func (s *TaskService) SavePlanTemplate(p principal.Principal, in dto.PlanTemplateInput) (uint64, error) {
	if in.ID > 0 && !p.IsManager() {
		return 0, apperr.Forbidden("仅主管或管理员可编辑周期计划任务")
	}
	if strings.TrimSpace(in.Title) == "" {
		return 0, apperr.BadRequest("任务标题不能为空")
	}
	category := in.Category
	if category == "" {
		category = TaskCategoryOperation
	}
	if category != TaskCategoryInspection && category != TaskCategoryOperation {
		return 0, apperr.BadRequest("任务类别不合法")
	}
	if category != TaskCategoryOperation {
		in.OperationProcess = ""
	}
	switch in.Freq {
	case "day":
	case "week":
		if len(in.Weekdays) == 0 {
			return 0, apperr.BadRequest("请选择重复的星期")
		}
		for _, d := range in.Weekdays {
			if d < 1 || d > 7 {
				return 0, apperr.BadRequest("星期取值不合法")
			}
		}
	default:
		return 0, apperr.BadRequest("重复频率不合法")
	}
	if in.IntervalVal < 1 {
		in.IntervalVal = 1
	}
	if in.OwnerMode != "fixed" && in.OwnerMode != "onduty" {
		return 0, apperr.BadRequest("负责人模式不合法")
	}
	ownerIDs := entity.IDList{}
	if in.OwnerMode == "fixed" {
		if len(in.OwnerIDs) == 0 {
			return 0, apperr.BadRequest("请选择固定负责人")
		}
		for _, raw := range in.OwnerIDs {
			id := parseID(raw)
			if id == 0 {
				return 0, apperr.BadRequest("负责人不存在")
			}
			u, err := s.repo.FindUserByID(id)
			if err != nil || u.Status != "active" {
				return 0, apperr.BadRequest("负责人不存在或已停用")
			}
			ownerIDs = append(ownerIDs, id)
		}
	}
	if in.TaskTime == "" {
		in.TaskTime = "09:00"
	}
	items := entity.CodeList{}
	if category == TaskCategoryOperation {
		in.Items = nil
	} else {
		for _, line := range in.Items {
			if v := strings.TrimSpace(line); v != "" {
				items = append(items, v)
			}
		}
		if len(items) == 0 {
			items = entity.CodeList{"现场检查并记录结果"}
		}
	}
	var projPtr *uint64
	if projID := parseID(in.ProjectID); projID > 0 {
		proj, err := s.repo.ProjectByID(projID)
		if err != nil {
			return 0, apperr.BadRequest("项目不存在")
		}
		if proj.Status == "done" {
			return 0, apperr.Rule("项目已结项，禁止新建周期任务")
		}
		projPtr = &projID
	}
	var endPtr *string
	if in.EndDate != "" {
		if in.EndDate < dateutil.Today() {
			return 0, apperr.BadRequest("结束日期不得早于今天")
		}
		endPtr = &in.EndDate
	}
	startDate := in.StartDate
	if startDate == "" || len(startDate) != 10 {
		startDate = dateutil.Today()
	}
	rec := repository.PlanTemplateRecord{
		Title: strings.TrimSpace(in.Title), Category: category, Description: in.Description,
		OperationProcess: in.OperationProcess, Freq: in.Freq, IntervalVal: in.IntervalVal,
		Weekdays: entity.IDList(in.Weekdays), MonthDays: entity.IDList(in.MonthDays),
		TaskTime: in.TaskTime, OwnerMode: in.OwnerMode, OwnerIDs: ownerIDs,
		StartDate: startDate, EndDate: endPtr, Items: items, SkipWeekend: in.SkipWeekend, SkipHoliday: in.SkipHoliday,
		ProjectID: projPtr,
		EnvCode: in.EnvCode, Active: in.Active == nil || *in.Active,
		Operator: p.UserID,
	}
	now := time.Now()
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if in.ID > 0 {
			rec.ID = in.ID
			rec.Version = in.Version
			if err := s.repo.UpdatePlanTemplateTx(tx, rec, now); err != nil {
				return err
			}
			id = in.ID
		} else {
			newID, err := s.repo.InsertPlanTemplateTx(tx, rec, now)
			if err != nil {
				return err
			}
			id = newID
		}
		return s.auditTx(tx, p, "task.plan_template_save", "plan_task_template", uintToString(id), in)
	})
	if err != nil {
		return 0, err
	}
	// 保存后幂等补生成今日命中的实例（供编辑/新建后立即生效）
	if rec.Active {
		if _, err := s.generatePlanDate(dateutil.Today()); err != nil {
			return id, err
		}
	}
	return id, nil
}

// ListPlanTemplates 读取周期计划模板列表（含停用）。
func (s *TaskService) ListPlanTemplates() []dto.PlanTemplateRow {
	return query.New(s.repo).ListPlanTemplates()
}

// DeletePlanTemplate 软删除周期计划模板，删除后不再生成新实例。
func (s *TaskService) DeletePlanTemplate(p principal.Principal, id uint64) error {
	if _, err := s.repo.PlanTemplateByID(id); err != nil {
		return apperr.NotFound("周期任务模板不存在")
	}
	now := time.Now()
	if err := s.repo.SoftDeletePlanTemplate(id, now); err != nil {
		return err
	}
	s.audit(p, "task.plan_template_delete", "plan_task_template", uintToString(id), nil)
	return nil
}

// SetPlanTemplateStatus 启停周期计划模板。
func (s *TaskService) SetPlanTemplateStatus(p principal.Principal, id uint64, active bool) error {
	n, err := s.repo.SetPlanTemplateActive(id, active, p.UserID, time.Now())
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.NotFound("周期任务模板不存在")
	}
	s.audit(p, "task.plan_template_status", "plan_task_template", uintToString(id), map[string]bool{"active": active})
	return nil
}

// PlanTemplateNextRun 计算周期模板下次执行时间（日期 + 计划时间）；停用或已过结束日期返回空。
func (s *TaskService) PlanTemplateNextRun(tpl entity.PlanTaskTemplate) string {
	if !tpl.Active {
		return ""
	}
	today := dateutil.Today()
	if tpl.EndDate != nil && *tpl.EndDate != "" && *tpl.EndDate < today {
		return ""
	}
	cur := dateutil.Parse(today)
	for i := 0; i < 366; i++ {
		cur = cur.AddDate(0, 0, 1)
		ds := cur.Format(dateutil.DateLayout)
		if !planTemplateHits(tpl, ds) {
			continue
		}
		if tpl.SkipWeekend && dateutil.Weekday(ds) >= 6 {
			continue
		}
		if tpl.SkipHoliday {
			isHoliday, _ := s.repo.IsHoliday(ds)
			if isHoliday {
				continue
			}
		}
		return ds + " " + tpl.TaskTime
	}
	return ""
}

// planTemplateHits 判断模板在某业务日期是否应生成实例。
func planTemplateHits(tpl entity.PlanTaskTemplate, date string) bool {
	anchor := tpl.StartDate
	if len(anchor) != 10 {
		anchor = date
	}
	switch tpl.Freq {
	case "day":
		return true
	case "week":
		if !tpl.Weekdays.Contains(uint64(dateutil.Weekday(date))) {
			return false
		}
		if tpl.IntervalVal <= 1 {
			return true
		}
		weeks := dateutil.DaysDiff(dateutil.WeekStart(anchor), dateutil.WeekStart(date)) / 7
		return weeks >= 0 && weeks%tpl.IntervalVal == 0
	}
	return false
}

// generatePlanDate 生成某业务日期的周期计划任务实例，按 dedupe_key 幂等。
func (s *TaskService) generatePlanDate(date string) (int, error) {
	templates, err := s.repo.ActivePlanTemplates()
	if err != nil || len(templates) == 0 {
		return 0, err
	}
	// 命中的项目一次性取状态
	projIDs := make([]uint64, 0, len(templates))
	for _, tpl := range templates {
		if tpl.ProjectID != nil {
			projIDs = append(projIDs, *tpl.ProjectID)
		}
	}
	projStatus := map[uint64]string{}
	if len(projIDs) > 0 {
		if ps, err := s.repo.ProjectStatuses(projIDs); err == nil {
			projStatus = ps
		}
	}
	// 当天全部在班人员（任一班次，状态正常），供当班人模式使用
	proj, _ := s.Sched.projectionFor(date)
	onDuty := entity.IDList{}
	seen := map[uint64]bool{}
	for _, e := range proj {
		if e.Status == "normal" && !seen[e.UserID] {
			seen[e.UserID] = true
			onDuty = append(onDuty, e.UserID)
		}
	}
	existing := map[string]bool{}
	if keys, err := s.repo.TaskDedupeKeys(date); err == nil {
		for _, k := range keys {
			existing[k] = true
		}
	}
	created := 0
	for _, tpl := range templates {
		if tpl.EndDate != nil && *tpl.EndDate != "" && date > *tpl.EndDate {
			continue
		}
		if tpl.ProjectID != nil && projStatus[*tpl.ProjectID] == "done" {
			continue
		}
		if !planTemplateHits(tpl, date) {
			continue
		}
		// 独立开关：跳过周末 / 跳过节假日
		if tpl.SkipWeekend && dateutil.Weekday(date) >= 6 {
			continue
		}
		if tpl.SkipHoliday {
			isHoliday, _ := s.repo.IsHoliday(date)
			if isHoliday {
				continue
			}
		}
		executors := tpl.OwnerIDs
		if tpl.OwnerMode != "fixed" || len(executors) == 0 {
			executors = onDuty
		}
		if len(executors) == 0 {
			continue
		}
		n, err := s.createPlanGenerated(tpl, date, executors[0], executors, existing)
		if err != nil {
			return created, err
		}
		created += n
	}
	return created, nil
}

// createPlanGenerated 按模板生成一条计划任务实例（幂等）。
func (s *TaskService) createPlanGenerated(tpl entity.PlanTaskTemplate, date string, assignee uint64, executors entity.IDList, existing map[string]bool) (int, error) {
	if assignee == 0 {
		return 0, nil
	}
	key := fmt.Sprintf("ptpl:%d|%s|%d", tpl.ID, date, assignee)
	if existing[key] {
		return 0, nil
	}
	items := []string(tpl.Items)
	if tpl.Category != TaskCategoryOperation {
		if len(items) == 0 {
			items = []string{"现场检查并记录结果"}
		}
	} else {
		items = nil
	}
	now := time.Now()
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		no, err := nextNo(tx, "task", strings.ReplaceAll(date, "-", ""), "XJ", 2)
		if err != nil {
			return err
		}
		taskID, err := s.repo.InsertTaskTx(tx, repository.TaskInsert{
			TaskNo: no, Kind: "plan", Category: tpl.Category, Title: tpl.Title, PlanTemplateID: &tpl.ID, ProjectID: tpl.ProjectID,
			EnvCode: tpl.EnvCode, TaskDate: date, TaskTime: tpl.TaskTime,
			AssigneeID: assignee, OriginAssigneeID: assignee, ExecutorIDs: executors,
			Status: "todo", Description: tpl.Description, OperationProcess: tpl.OperationProcess,
			ItemTotal: len(items), RequiredTotal: len(items), DedupeKey: &key, Now: now,
		})
		if err != nil {
			return err
		}
		if len(items) > 0 {
			return s.repo.InsertPlanItemsTx(tx, taskID, items, now)
		}
		return nil
	})
	if err != nil {
		// 唯一键冲突说明已生成过，按幂等跳过。
		if dbx.IsDuplicate(err) {
			return 0, nil
		}
		return 0, err
	}
	existing[key] = true
	return 1, nil
}
