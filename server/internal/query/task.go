package query

import (
	"strconv"
	"strings"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
)

// TaskJoinSelect / TaskJoinTables 是任务读取关联人员、班组、取消人、项目、班次与模板的公共片段。
const TaskJoinSelect = `tasks.*,
	COALESCE(a.name, '') AS assignee_name, COALESCE(a.emp_no, '') AS assignee_emp_no, COALESCE(a.role, '') AS assignee_role,
	a.team_id AS assignee_team_id, COALESCE(at.name, '') AS assignee_team,
	COALESCE(oa.name, '') AS origin_name, COALESCE(oa.emp_no, '') AS origin_emp_no, COALESCE(oa.role, '') AS origin_role,
	oa.team_id AS origin_team_id, COALESCE(oat.name, '') AS origin_team,
	COALESCE(cb.name, '') AS cancel_name, COALESCE(cber.name, '') AS completed_by_name,
	COALESCE(p.name, '') AS project_name, COALESCE(sh.name, '') AS shift_name,
	COALESCE(it.name, '') AS template_name`

// TaskJoinTables 是 TaskJoinSelect 依赖的关联表。
var TaskJoinTables = []string{
	"LEFT JOIN sys_user a ON a.id = tasks.assignee_id AND a.deleted_at IS NULL",
	"LEFT JOIN teams at ON at.id = a.team_id AND at.deleted_at IS NULL",
	"LEFT JOIN sys_user oa ON oa.id = tasks.origin_assignee_id AND oa.deleted_at IS NULL",
	"LEFT JOIN teams oat ON oat.id = oa.team_id AND oat.deleted_at IS NULL",
	"LEFT JOIN sys_user cb ON cb.id = tasks.cancelled_by AND cb.deleted_at IS NULL",
	"LEFT JOIN sys_user cber ON cber.id = tasks.completed_by AND cber.deleted_at IS NULL",
	"LEFT JOIN projects p ON p.id = tasks.project_id AND p.deleted_at IS NULL",
	"LEFT JOIN shifts sh ON sh.id = tasks.shift_id AND sh.deleted_at IS NULL",
	"LEFT JOIN inspection_templates it ON it.id = tasks.template_id AND it.deleted_at IS NULL",
}

// TaskJoined 是任务与人员/班组/取消人/项目/班次/模板关联后的原始读取行。
type TaskJoined struct {
	entity.Task
	AssigneeName   string
	AssigneeEmpNo  string
	AssigneeRole   string
	AssigneeTeamID *uint64
	AssigneeTeam   string
	OriginName     string
	OriginEmpNo    string
	OriginRole     string
	OriginTeamID   *uint64
	OriginTeam     string
	CancelName     string
	CompletedByName string
	ProjectName    string
	ShiftName      string
	TemplateName   string
}

// taskSelectSQL 复用统一 JOIN 结构，列表与详情都用一条 SQL 补齐关联名称。
func taskSelectSQL() string {
	return "SELECT " + TaskJoinSelect + " FROM tasks " + strings.Join(TaskJoinTables, " ")
}

// taskExecutorCond 返回「本人执行任务」的过滤条件：主责任人或执行对象数组包含本人。
// executor_ids 为 JSON 数组，MySQL 走 MEMBER OF，PostgreSQL 走 jsonb @> 包含判断。
func (q *Queries) taskExecutorCond() string {
	if q.Repo.DB.DriverName() == "postgres" {
		return "(tasks.assignee_id = ? OR tasks.executor_ids::jsonb @> ?::jsonb)"
	}
	return "(tasks.assignee_id = ? OR ? MEMBER OF (tasks.executor_ids->'$'))"
}

// taskExecutorArg 返回执行对象包含判断的参数：MySQL 传数值，PostgreSQL 传单元素 JSON 数组文本。
func (q *Queries) taskExecutorArg(userID uint64) interface{} {
	if q.Repo.DB.DriverName() == "postgres" {
		return "[" + strconv.FormatUint(userID, 10) + "]"
	}
	return userID
}

// myTaskCond 返回「我的任务」过滤条件（子查询内使用，不带表名前缀）：
// 主责任人或执行对象数组包含本人。
func (q *Queries) myTaskCond(userID uint64) (string, []interface{}) {
	if q.Repo.DB.DriverName() == "postgres" {
		return "(assignee_id = ? OR executor_ids::jsonb @> ?::jsonb)",
			[]interface{}{userID, "[" + strconv.FormatUint(userID, 10) + "]"}
	}
	return "(assignee_id = ? OR ? MEMBER OF (executor_ids->'$'))",
		[]interface{}{userID, userID}
}

func (q *Queries) taskConds(p principal.Principal, in dto.TaskQuery) (string, []interface{}) {
	var c conds
	if in.Status != "" {
		c.add("tasks.status = ?", in.Status)
	}
	if in.Category != "" {
		c.add("tasks.category = ?", in.Category)
	}
	if in.ProjectID > 0 {
		c.add("tasks.project_id = ?", in.ProjectID)
	}
	if in.Assignee > 0 {
		c.add(q.taskExecutorCond(), in.Assignee, q.taskExecutorArg(in.Assignee))
	}
	if in.Mine {
		c.add(q.taskExecutorCond(), p.UserID, q.taskExecutorArg(p.UserID))
	}
	if in.Date != "" {
		c.add("tasks.task_date = ?", in.Date)
	}
	if in.DateFrom != "" {
		c.add("tasks.task_date >= ?", in.DateFrom)
	}
	if in.DateTo != "" {
		c.add("tasks.task_date <= ?", in.DateTo)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		c.add("(tasks.title LIKE ? OR tasks.task_no LIKE ?)", like, like)
	}
	return c.where(), c.values()
}

// MapTaskJoined 将关联行映射为任务列表读模型。
func (q *Queries) MapTaskJoined(tasks []TaskJoined) []dto.TaskRow {
	today := dateutil.Today()
	out := make([]dto.TaskRow, 0, len(tasks))
	for _, t := range tasks {
		category := t.Category
		if category == "" {
			category = "inspection"
		}
		row := dto.TaskRow{ID: t.ID, TaskNo: t.TaskNo, Title: t.Title, Kind: t.Kind, Category: category, EnvCode: t.EnvCode,
			TaskDate: t.TaskDate, TaskTime: t.TaskTime,
			Assignee: dto.UserBrief{ID: t.AssigneeID, EmpNo: t.AssigneeEmpNo, Name: t.AssigneeName,
				Role: t.AssigneeRole, TeamID: leaveDerefID(t.AssigneeTeamID), Team: t.AssigneeTeam},
			OriginAssignee: dto.UserBrief{ID: t.OriginAssigneeID, EmpNo: t.OriginEmpNo, Name: t.OriginName,
				Role: t.OriginRole, TeamID: leaveDerefID(t.OriginTeamID), Team: t.OriginTeam},
			Status: t.Status, Description: t.Description, OperationProcess: t.OperationProcess, ExecutionResult: t.ExecutionResult,
			PlanTemplateID: t.PlanTemplateID,
			Progress: dto.TaskProgress{Done: t.ItemDone, Total: t.ItemTotal}, Abnormal: t.AbnormalTotal,
			Overdue:        t.TaskDate < today && (t.Status == "todo" || t.Status == "doing"),
			ReassignedFrom: t.ReassignedFrom, Version: t.Version, CreatedAt: t.CreatedAt,
			CancelReason: t.CancelReason, CancelledAt: t.CancelledAt, CompletedAt: t.CompletedAt}
		if t.CancelledBy != nil {
			row.CancelledByName = t.CancelName
		}
		if t.CompletedBy != nil {
			row.CompletedByName = t.CompletedByName
		}
		if t.ProjectID != nil {
			row.ProjectID = *t.ProjectID
			row.ProjectName = t.ProjectName
		}
		if t.ShiftID != nil {
			row.ShiftID = *t.ShiftID
			row.ShiftName = t.ShiftName
		}
		out = append(out, row)
	}
	q.attachExecutors(tasks, out)
	return out
}

// attachExecutors 为任务行补齐执行对象简报；存量数据没有 executor_ids 时回退主责任人。
func (q *Queries) attachExecutors(tasks []TaskJoined, rows []dto.TaskRow) {
	idSet := map[uint64]bool{}
	for _, t := range tasks {
		for _, id := range t.ExecutorIDs {
			idSet[id] = true
		}
	}
	var briefs map[uint64]dto.UserBrief
	if len(idSet) > 0 {
		ids := make([]uint64, 0, len(idSet))
		for id := range idSet {
			ids = append(ids, id)
		}
		briefs = q.Repo.UserBriefs(ids...)
	}
	for i := range rows {
		if len(tasks[i].ExecutorIDs) == 0 {
			rows[i].Executors = []dto.UserBrief{rows[i].Assignee}
			continue
		}
		exec := make([]dto.UserBrief, 0, len(tasks[i].ExecutorIDs))
		for _, id := range tasks[i].ExecutorIDs {
			if b, ok := briefs[id]; ok {
				exec = append(exec, b)
			}
		}
		if len(exec) == 0 {
			exec = []dto.UserBrief{rows[i].Assignee}
		}
		rows[i].Executors = exec
	}
}

// List 读取任务列表（按业务条件，最多一页）。
func (q *Queries) List(in dto.TaskQuery) []dto.TaskRow {
	where, args := q.taskConds(principal.Principal{}, in)
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 20
	}
	args = append(args, in.Size, (in.Page-1)*in.Size)
	var tasks []TaskJoined
	_ = q.selectx(&tasks, taskSelectSQL()+where+
		" ORDER BY tasks.task_date DESC, tasks.task_time DESC, tasks.id DESC LIMIT ? OFFSET ?", args...)
	return q.MapTaskJoined(tasks)
}

// DashboardMine 取今日我的任务列表与数量（同一条 SQL，COUNT(*) OVER() 在 LIMIT 前统计）。
func (q *Queries) DashboardMine(p principal.Principal, date string, size int) ([]dto.TaskRow, int64) {
	var tasks []struct {
		TaskJoined
		MyOpenTotal int64 `db:"my_open_total"`
	}
	stmt := "SELECT " + TaskJoinSelect +
		", COALESCE(SUM(CASE WHEN tasks.status IN ('todo', 'doing') THEN 1 ELSE 0 END) OVER(), 0) AS my_open_total FROM tasks " +
		strings.Join(TaskJoinTables, " ") +
		" WHERE " + q.taskExecutorCond() + " AND tasks.task_date = ?" +
		" ORDER BY tasks.task_date DESC, tasks.task_time DESC, tasks.id DESC LIMIT ?"
	_ = q.selectx(&tasks, stmt, p.UserID, q.taskExecutorArg(p.UserID), date, size)
	if len(tasks) == 0 {
		return []dto.TaskRow{}, 0
	}
	rows := make([]TaskJoined, 0, len(tasks))
	for _, t := range tasks {
		rows = append(rows, t.TaskJoined)
	}
	return q.MapTaskJoined(rows), tasks[0].MyOpenTotal
}

// ListFor 读取任务列表、总数与状态角标计数。
func (q *Queries) ListFor(p principal.Principal, in dto.TaskQuery) ([]dto.TaskRow, int64, map[string]int64) {
	where, args := q.taskConds(p, in)
	counts := map[string]int64{}
	if !in.All {
		// 角标按状态一次分组统计，不随状态/人员/关键字过滤变化。
		cq := in
		cq.Status, cq.Mine, cq.Assignee, cq.Keyword = "", false, 0, ""
		cwhere, cargs := q.taskConds(p, cq)
		var grouped []struct {
			Status string `db:"status"`
			N      int64  `db:"n"`
		}
		_ = q.selectx(&grouped, "SELECT status, COUNT(*) AS n FROM tasks"+cwhere+" GROUP BY status", cargs...)
		counts = map[string]int64{"all": 0, "todo": 0, "doing": 0, "done": 0, "cancelled": 0}
		for _, it := range grouped {
			counts["all"] += it.N
			counts[it.Status] = it.N
		}
	}
	if in.All {
		var all []TaskJoined
		_ = q.selectx(&all, "SELECT "+TaskJoinSelect+" FROM tasks "+
			strings.Join(TaskJoinTables, " ")+where+
			" ORDER BY tasks.task_date DESC, tasks.task_time DESC, tasks.id DESC", args...)
		return q.MapTaskJoined(all), int64(len(all)), counts
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.Size <= 0 {
		in.Size = 20
	}
	listArgs := append(append([]interface{}{}, args...), in.Size, (in.Page-1)*in.Size)
	// 总数由窗口函数随列表一起返回，省掉单独的 COUNT 查询。
	var tasks []struct {
		TaskJoined
		TotalCount int64 `db:"total_count"`
	}
	_ = q.selectx(&tasks, "SELECT "+TaskJoinSelect+", COUNT(*) OVER() AS total_count FROM tasks "+
		strings.Join(TaskJoinTables, " ")+where+
		" ORDER BY tasks.created_at DESC, tasks.id DESC LIMIT ? OFFSET ?", listArgs...)
	var total int64
	if len(tasks) > 0 {
		total = tasks[0].TotalCount
	} else if in.Page > 1 {
		// 仅越界页需要回查总数；第 1 页为空说明结果就是 0 条。
		_ = q.getx(&total, "SELECT COUNT(*) FROM tasks"+where, args...)
	}
	joined := make([]TaskJoined, 0, len(tasks))
	for _, t := range tasks {
		joined = append(joined, t.TaskJoined)
	}
	return q.MapTaskJoined(joined), total, counts
}

// PlanTemplateInstances 读取某周期计划模板生成的任务实例（含关联人员信息，最新在前）。
func (q *Queries) PlanTemplateInstances(templateID uint64, limit int) []dto.TaskRow {
	var tasks []TaskJoined
	_ = q.selectx(&tasks, taskSelectSQL()+" WHERE tasks.plan_template_id = ?"+
		" ORDER BY tasks.task_date DESC, tasks.task_time DESC, tasks.id DESC LIMIT ?", templateID, limit)
	return q.MapTaskJoined(tasks)
}

// Stats 读取任务统计角标。
func (q *Queries) Stats(p principal.Principal, projectID uint64) map[string]int64 {
	out := map[string]int64{}
	filter := ""
	var filterArgs []interface{}
	if projectID > 0 {
		filter = " AND project_id = ?"
		filterArgs = append(filterArgs, projectID)
	}
	count := func(extra string, extraArgs ...interface{}) int64 {
		var n int64
		args := append(append([]interface{}{}, extraArgs...), filterArgs...)
		_ = q.getx(&n, "SELECT COUNT(*) FROM tasks WHERE 1 = 1"+extra+filter, args...)
		return n
	}
	total := count("")
	todo := count(" AND status = ?", "todo")
	doing := count(" AND status = ?", "doing")
	done := count(" AND status = ?", "done")
	cancelled := count(" AND status = ?", "cancelled")
	abnormal := count(" AND status IN (?, ?, ?) AND abnormal_total > 0", "todo", "doing", "done")
	var mine int64
	_ = q.getx(&mine, "SELECT COUNT(*) FROM tasks WHERE "+q.taskExecutorCond()+" AND status IN (?, ?)",
		p.UserID, q.taskExecutorArg(p.UserID), "todo", "doing")
	out["total"], out["todo"], out["doing"], out["done"], out["cancelled"], out["abnormal"], out["mine"] = total, todo, doing, done, cancelled, abnormal, mine
	return out
}

// Get 读取任务详情整页：任务、检查项与模板名称。
func (q *Queries) Get(id uint64) (*dto.TaskDetail, error) {
	var joined TaskJoined
	if err := q.getx(&joined, taskSelectSQL()+" WHERE tasks.id = ?", id); err != nil {
		return nil, apperr.NotFound("任务不存在")
	}
	if joined.Category == "" {
		joined.Category = "inspection"
	}
	rows := q.MapTaskJoined([]TaskJoined{joined})
	var items []entity.TaskItem
	if joined.Category != "operation" {
		_ = q.selectx(&items, "SELECT * FROM task_items WHERE task_id = ? ORDER BY sort_no", id)
	}
	itemRows := make([]dto.TaskItemRow, 0, len(items))
	for _, it := range items {
		itemRows = append(itemRows, dto.TaskItemRow{ID: it.ID, Title: it.Title, Required: it.Required, Done: it.Done,
			Abnormal: it.Abnormal, Result: it.Result, IncidentID: it.IncidentID, SortNo: it.SortNo, DoneAt: it.DoneAt, Version: it.Version})
	}
	var handovers []entity.TaskHandover
	_ = q.selectx(&handovers, "SELECT * FROM task_handovers WHERE task_id = ? ORDER BY id", id)
	if handovers == nil {
		handovers = []entity.TaskHandover{}
	}
	return &dto.TaskDetail{Task: rows[0], Items: itemRows, Template: joined.TemplateName, Handovers: handovers}, nil
}
