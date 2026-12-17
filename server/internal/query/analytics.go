package query

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/domain/enum"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
)

func idString(v uint64) string { return strconv.FormatUint(v, 10) }

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// ---------- 导航概览 ----------

type overviewCounts struct {
	MyTasks       int64
	TodoTasks     int64
	OpenIncidents int64
	PendingLeaves int64
	PendingImps   int64
}

// Overview 只返回导航角标所需计数（一条 SQL）。
// 故障角标：主管/管理员统计全部，值班员只统计与自己相关（责任人数组或登记人包含本人）的故障。
func (q *Queries) Overview(p principal.Principal) *dto.OverviewMetrics {
	var cnt overviewCounts
	openIncidents := "(SELECT count(*) FROM incidents WHERE status <> 'closed')"
	openIncArgs := []interface{}{}
	if !p.IsManager() {
		if q.Repo.DB.DriverName() == "postgres" {
			openIncidents = "(SELECT count(*) FROM incidents WHERE status <> 'closed' AND (owner_id = ? OR reporter_id = ? OR owner_ids::jsonb @> ?::jsonb))"
			openIncArgs = []interface{}{p.UserID, p.UserID, "\"" + strconv.FormatUint(p.UserID, 10) + "\""}
		} else {
			// MEMBER OF 可命中 owner_ids 多值索引
			openIncidents = "(SELECT count(*) FROM incidents WHERE status <> 'closed' AND (owner_id = ? OR reporter_id = ? OR ? MEMBER OF (owner_ids->'$')))"
			openIncArgs = []interface{}{p.UserID, p.UserID, strconv.FormatUint(p.UserID, 10)}
		}
	}
	// 我的任务角标：主责任人或执行对象数组包含本人（执行对象随当班共担同步）
	// my_tasks 子查询占位符在前，其后依次是：task_date、故障子查询参数、todo_tasks 的 task_date
	myTasksCond, myTasksArgs := q.myTaskCond(p.UserID)
	args := append(append(append([]interface{}{}, myTasksArgs...), dateutil.Today()), openIncArgs...)
	args = append(args, dateutil.Today())
	_ = q.getx(&cnt, `SELECT
		(SELECT count(*) FROM tasks WHERE `+myTasksCond+` AND task_date = ? AND status IN ('todo','doing')) AS my_tasks,
		`+openIncidents+` AS open_incidents,
		(SELECT count(*) FROM tasks WHERE task_date = ? AND status IN ('todo','doing')) AS todo_tasks,
		(SELECT count(*) FROM leave_requests WHERE status = 'pending') AS pending_leaves,
		(SELECT count(*) FROM improvements WHERE status = 'pending' AND deleted_at IS NULL) AS pending_imps`,
		args...)
	res := &dto.OverviewMetrics{MyTasks: int(cnt.MyTasks), TodoTasks: int(cnt.TodoTasks), OpenIncidents: int(cnt.OpenIncidents)}
	if p.IsManager() {
		res.PendingApprovals = int(cnt.PendingLeaves + cnt.PendingImps)
	}
	return res
}

// ---------- 值班台 ----------

type dashEntryJoined struct {
	entity.ScheduleEntry
	UserEmpNo     string  `db:"user_emp_no"`
	UserName      string  `db:"user_name"`
	UserRole      string  `db:"user_role"`
	UserTeamID    *uint64 `db:"user_team_id"`
	UserTeam      string  `db:"user_team"`
	PlannedEmpNo  string  `db:"planned_emp_no"`
	PlannedName   string  `db:"planned_name"`
	PlannedRole   string  `db:"planned_role"`
	PlannedTeamID *uint64 `db:"planned_team_id"`
	PlannedTeam   string  `db:"planned_team"`
	ShiftJoinID   *uint64 `db:"shift_join_id"`
	ShiftName     string  `db:"shift_name"`
	ShiftStart    string  `db:"shift_start"`
	ShiftEnd      string  `db:"shift_end"`
	ShiftColor    string  `db:"shift_color"`
}

const dashScheduleSQL = `SELECT e.*,
		COALESCE(u.emp_no, '') AS user_emp_no, COALESCE(u.name, '') AS user_name, COALESCE(u.role, '') AS user_role,
		u.team_id AS user_team_id, COALESCE(ut.name, '') AS user_team,
		COALESCE(pu.emp_no, '') AS planned_emp_no, COALESCE(pu.name, '') AS planned_name, COALESCE(pu.role, '') AS planned_role,
		pu.team_id AS planned_team_id, COALESCE(pt.name, '') AS planned_team,
		sh.id AS shift_join_id, COALESCE(sh.name, '') AS shift_name, COALESCE(sh.start_time, '') AS shift_start,
		COALESCE(sh.end_time, '') AS shift_end, COALESCE(sh.color, '') AS shift_color
	FROM schedule_entries e
	LEFT JOIN sys_user u ON u.id = e.user_id AND u.deleted_at IS NULL
	LEFT JOIN teams ut ON ut.id = u.team_id AND ut.deleted_at IS NULL
	LEFT JOIN sys_user pu ON pu.id = e.planned_user_id AND pu.deleted_at IS NULL
	LEFT JOIN teams pt ON pt.id = pu.team_id AND pt.deleted_at IS NULL
	LEFT JOIN shifts sh ON sh.id = e.shift_id AND sh.deleted_at IS NULL
	WHERE e.entry_date = ?
	ORDER BY sh.start_time, e.id`

// DashSchedule 读取指定日期的当班记录并按班次分组；empty 表示当天尚未物化。
func (q *Queries) DashSchedule(today string) ([]dto.DashShift, int, bool) {
	var entries []dashEntryJoined
	_ = q.selectx(&entries, dashScheduleSQL, today)
	if len(entries) == 0 {
		return []dto.DashShift{}, 0, true
	}
	groups := map[uint64]*dto.DashShift{}
	order := make([]uint64, 0)
	onDuty := 0
	for _, e := range entries {
		if e.ShiftJoinID == nil {
			continue
		}
		sh := entity.Shift{ID: *e.ShiftJoinID, Name: e.ShiftName, StartTime: e.ShiftStart,
			EndTime: e.ShiftEnd, Color: e.ShiftColor}
		g, ok := groups[sh.ID]
		if !ok {
			g = &dto.DashShift{Shift: sh, People: []dto.DashPerson{}}
			groups[sh.ID] = g
			order = append(order, sh.ID)
		}
		if e.Status == "normal" {
			onDuty++
		}
		dp := dto.DashPerson{User: dto.UserBrief{ID: e.UserID, EmpNo: e.UserEmpNo, Name: e.UserName,
			Role: e.UserRole, TeamID: derefID(e.UserTeamID), Team: e.UserTeam}, ShiftID: e.ShiftID}
		if e.PlannedUserID != e.UserID {
			dp.Planned = &dto.UserBrief{ID: e.PlannedUserID, EmpNo: e.PlannedEmpNo, Name: e.PlannedName,
				Role: e.PlannedRole, TeamID: derefID(e.PlannedTeamID), Team: e.PlannedTeam}
		}
		g.People = append(g.People, dp)
	}
	out := make([]dto.DashShift, 0, len(order))
	for _, id := range order {
		out = append(out, *groups[id])
	}
	return out, onDuty, false
}

// DashboardProjects 返回首屏项目卡片（最多 limit 个）。
func (q *Queries) DashboardProjects(limit int) []dto.ProjectRow {
	rows := q.ListProjects("", "")
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	if rows == nil {
		rows = []dto.ProjectRow{}
	}
	return rows
}

// DashIncidents 一条 JOIN 取回近 30 天、未关闭与已关闭带归因的故障，
// 再在内存里算出未关闭 Top6、P1 数量与重点提醒分组。
func (q *Queries) DashIncidents() ([]dto.IncidentRow, int, bool, []dto.IncidentGroup) {
	last30 := dateutil.AddDays(dateutil.Today(), -29)
	query := "SELECT " + IncidentJoinSelect + " FROM incidents " + strings.Join(IncidentJoinTables, " ") +
		` WHERE incidents.created_at >= ? OR incidents.status <> ? OR (incidents.status = ? AND incidents.attribution <> '')` +
		" ORDER BY CASE incidents.level WHEN 'P1' THEN 1 WHEN 'P2' THEN 2 WHEN 'P3' THEN 3 WHEN 'P4' THEN 4 ELSE 5 END, incidents.created_at DESC, incidents.id DESC"
	var joined []IncidentJoined
	_ = q.selectx(&joined, query, last30+" 00:00:00", "closed", "closed")

	rows := MapIncidentJoined(joined)
	open := make([]dto.IncidentRow, 0, 6)
	openCount, p1 := 0, 0
	for _, r := range rows {
		if r.Status == "closed" {
			continue
		}
		openCount++
		if r.Level == "P1" {
			p1++
		}
		if len(open) < 6 {
			open = append(open, r)
		}
	}

	type gkey struct {
		pid uint64
		cat string
	}
	groups := map[gkey]*dto.IncidentGroup{}
	latest := map[gkey]IncidentJoined{}
	order := make([]gkey, 0)
	for _, it := range joined {
		var pid uint64
		if it.ProjectID != nil {
			pid = *it.ProjectID
		}
		k := gkey{pid, it.Category}
		if it.Status == "closed" && it.Attribution != "" && it.ClosedAt != nil {
			cur, ok := latest[k]
			if !ok || cur.ClosedAt == nil || it.ClosedAt.After(*cur.ClosedAt) {
				latest[k] = it
			}
		}
		if it.CreatedAt.Format(dateutil.DateLayout) < last30 {
			continue
		}
		g, ok := groups[k]
		if !ok {
			catName := it.CategoryName
			if catName == "" {
				catName = it.Category
			}
			g = &dto.IncidentGroup{Key: fmt.Sprintf("%d|%s", pid, it.Category), ProjectID: pid,
				ProjectName: it.ProjectName, Category: it.Category, CategoryName: catName,
				FirstAt: it.CreatedAt, LastAt: it.CreatedAt, RecentTitle: it.Title, RecentCode: it.IncidentNo}
			groups[k] = g
			order = append(order, k)
		}
		g.Total++
		g.Count30++
		if it.Status != "closed" {
			g.OpenCount++
		}
		if it.CreatedAt.Before(g.FirstAt) {
			g.FirstAt = it.CreatedAt
		}
		if it.CreatedAt.After(g.LastAt) {
			g.LastAt = it.CreatedAt
			g.RecentTitle = it.Title
			g.RecentCode = it.IncidentNo
		}
	}

	reminders := []dto.IncidentGroup{}
	for _, k := range order {
		g := groups[k]
		g.Recurring = g.Count30 >= 3
		if l, ok := latest[k]; ok {
			g.LatestAttr = l.Attribution
			g.LatestAttrName = l.AttributionName
			if g.LatestAttrName == "" {
				g.LatestAttrName = l.Attribution
			}
			g.OpsResponsible = attributionOps(l.AttributionExtra)
		}
		if g.Total > 1 && g.LastAt.After(g.FirstAt) {
			g.AvgGapDays = round1(g.LastAt.Sub(g.FirstAt).Hours() / 24 / float64(g.Total-1))
		}
		if g.Count30 >= 3 && g.OpsResponsible {
			reminders = append(reminders, *g)
		}
	}
	sort.Slice(reminders, func(i, j int) bool { return reminders[i].Count30 > reminders[j].Count30 })
	if len(reminders) > 2 {
		reminders = reminders[:2]
	}
	return open, openCount, p1 > 0, reminders
}

// attributionOps 直接解析归因字典的 extra 字段，避免为了判断运维责任再查字典。
func attributionOps(extra string) bool {
	if extra == "" {
		return false
	}
	var v struct {
		OpsResponsible bool `json:"ops_responsible"`
	}
	if json.Unmarshal([]byte(extra), &v) == nil {
		return v.OpsResponsible
	}
	return false
}

// DashLeaves 用一条 UNION 同时取待批 top3 与最近 4 条，待批总数由窗口函数带回。
func (q *Queries) DashLeaves(p principal.Principal) ([]dto.LeaveRow, []dto.LeaveRow, int64) {
	today := dateutil.Today()
	sel := "SELECT " + LeaveJoinSelect +
		", %d AS bucket, COUNT(*) OVER() AS bucket_total FROM leave_requests " +
		strings.Join(LeaveJoinTables, " ")
	pendingSQL := "(" + fmt.Sprintf(sel, 1) +
		" WHERE leave_requests.status = ? AND leave_requests.end_date >= ? ORDER BY leave_requests.id DESC LIMIT 3)"
	var c conds
	if !p.IsManager() {
		c.add(`(leave_requests.user_id = ? OR leave_requests.id IN
			(SELECT leave_id FROM leave_backups WHERE backup_user_id = ?))`, p.UserID, p.UserID)
	}
	// 待审批的请假已在待办表中展示，最近请假只取未过期且已处理的记录，避免重复和历史过期信息占位。
	c.add("leave_requests.status <> ?", "pending")
	c.add("leave_requests.end_date >= ?", today)
	recentSQL := "(" + fmt.Sprintf(sel, 2) + c.where() + " ORDER BY leave_requests.id DESC LIMIT 4)"

	var items []struct {
		LeaveJoined
		Bucket      int   `db:"bucket"`
		BucketTotal int64 `db:"bucket_total"`
	}
	args := append([]interface{}{"pending", today}, c.values()...)
	_ = q.selectx(&items, pendingSQL+" UNION ALL "+recentSQL, args...)

	pending := make([]LeaveJoined, 0, len(items))
	recent := make([]LeaveJoined, 0, len(items))
	var total int64
	for _, it := range items {
		if it.Bucket == 1 {
			pending = append(pending, it.LeaveJoined)
			total = it.BucketTotal
		}
	}
	for _, it := range items {
		if it.Bucket == 2 {
			recent = append(recent, it.LeaveJoined)
		}
	}
	// 合并成一次装饰，备班人员只查一次。
	all := append(append([]LeaveJoined{}, pending...), recent...)
	rows := q.MapLeaveJoined(all)
	return rows[:len(pending)], rows[len(pending):], total
}

// ---------- 归因分析 ----------

type gkey struct {
	project  uint64
	category string
}

// Attribution 汇总归因分布、等级分布与重复故障分组。
func (q *Queries) Attribution(rangeDays int, projectID uint64) (*dto.AttributionResult, error) {
	if rangeDays <= 0 {
		rangeDays = 30
	}
	from := dateutil.AddDays(dateutil.Today(), -(rangeDays - 1))
	var items []entity.Incident
	var ic conds
	ic.add("created_at >= ?", from+" 00:00:00")
	if projectID > 0 {
		ic.add("project_id = ?", projectID)
	}
	_ = q.selectx(&items, "SELECT * FROM incidents"+ic.where(), ic.values()...)
	res := &dto.AttributionResult{Days: rangeDays, Total: len(items), LevelCounts: map[string]int{"P1": 0, "P2": 0, "P3": 0, "P4": 0}}
	cats := q.Repo.DictMap("incident_category")
	attrs := q.Repo.DictItems("attribution")
	attrName, attrOps := attributionMeta(attrs)
	catCount := map[string]int{}
	attrCount := map[string]int{}
	var respSum, respN, closeSum, closeN int
	for _, it := range items {
		catCount[it.Category]++
		res.LevelCounts[it.Level]++
		if it.Status != "closed" {
			res.OpenCount++
		}
		if it.Attribution != "" {
			attrCount[it.Attribution]++
		}
		if attrOps(it.Attribution) {
			res.OpsCount++
		}
		if it.ResponseMinutes != nil {
			respSum += *it.ResponseMinutes
			respN++
		}
		if it.CloseMinutes != nil {
			closeSum += *it.CloseMinutes
			closeN++
		}
	}
	for code, n := range attrCount {
		pct := 0.0
		if res.Total > 0 {
			pct = round1(float64(n) / float64(res.Total) * 100)
		}
		res.AttributionStats = append(res.AttributionStats, dto.AttributionStat{
			Code: code, Name: attrName(code), Count: n, Percent: pct, Ops: attrOps(code),
		})
	}
	sort.Slice(res.AttributionStats, func(i, j int) bool {
		return res.AttributionStats[i].Count > res.AttributionStats[j].Count
	})
	if res.AttributionStats == nil {
		res.AttributionStats = []dto.AttributionStat{}
	}
	if res.Total > 0 {
		res.OpsRate = round1(float64(res.OpsCount) / float64(res.Total) * 100)
	}
	if respN > 0 {
		res.AvgResponse = round1(float64(respSum) / float64(respN))
	}
	if closeN > 0 {
		res.AvgClose = round1(float64(closeSum) / float64(closeN))
	}
	for code, n := range catCount {
		name := cats[code]
		if name == "" {
			name = code
		}
		pct := 0.0
		if res.Total > 0 {
			pct = round1(float64(n) / float64(res.Total) * 100)
		}
		res.Distribution = append(res.Distribution, dto.CategoryStat{Category: code, CategoryName: name, Count: n, Percent: pct})
	}
	sort.Slice(res.Distribution, func(i, j int) bool { return res.Distribution[i].Count > res.Distribution[j].Count })
	if res.Distribution == nil {
		res.Distribution = []dto.CategoryStat{}
	}
	res.Groups = q.attributionGroups(attrs, cats, rangeDays)
	if projectID > 0 {
		filtered := []dto.IncidentGroup{}
		for _, g := range res.Groups {
			if g.ProjectID == projectID {
				filtered = append(filtered, g)
			}
		}
		res.Groups = filtered
	}
	res.RecurringGroups = 0
	res.RepeatGroups = 0
	for _, g := range res.Groups {
		if g.Recurring {
			res.RecurringGroups++
		}
		if g.Total > 1 {
			res.RepeatGroups++
		}
	}
	return res, nil
}

func attributionMeta(items map[string]entity.DictItem) (func(code string) string, func(code string) bool) {
	name := func(code string) string {
		if code == "" {
			return ""
		}
		if d, ok := items[code]; ok {
			return d.Name
		}
		return code
	}
	ops := func(code string) bool {
		if code == "" {
			return false
		}
		d, ok := items[code]
		if !ok {
			return false
		}
		return attributionOps(d.Extra)
	}
	return name, ops
}

func (q *Queries) attributionGroups(attrs map[string]entity.DictItem, cats map[string]string, rangeDays int) []dto.IncidentGroup {
	from := dateutil.AddDays(dateutil.Today(), -(rangeDays - 1))
	last30 := dateutil.AddDays(dateutil.Today(), -29)
	var items []entity.Incident
	_ = q.selectx(&items, "SELECT * FROM incidents WHERE created_at >= ? ORDER BY id DESC", from+" 00:00:00")
	groups := map[gkey]*dto.IncidentGroup{}
	order := []gkey{}
	projects := q.Repo.ProjectMap()
	_, attrOps := attributionMeta(attrs)
	attrName, _ := attributionMeta(attrs)
	for _, it := range items {
		var pid uint64
		if it.ProjectID != nil {
			pid = *it.ProjectID
		}
		k := gkey{pid, it.Category}
		g, ok := groups[k]
		if !ok {
			catName := cats[it.Category]
			if catName == "" {
				catName = it.Category
			}
			g = &dto.IncidentGroup{Key: fmt.Sprintf("%d|%s", pid, it.Category), ProjectID: pid,
				ProjectName: projects[pid].Name, Category: it.Category, CategoryName: catName,
				FirstAt: it.CreatedAt, LastAt: it.CreatedAt, RecentTitle: it.Title, RecentCode: it.IncidentNo}
			groups[k] = g
			order = append(order, k)
		}
		g.Total++
		if it.Status != "closed" {
			g.OpenCount++
		}
		if g.FirstAt.IsZero() || it.CreatedAt.Before(g.FirstAt) {
			g.FirstAt = it.CreatedAt
		}
		if it.CreatedAt.Format(dateutil.DateLayout) >= last30 {
			g.Count30++
		}
		if it.CreatedAt.After(g.LastAt) {
			g.LastAt = it.CreatedAt
		}
	}

	// 一次性取出所有已关闭且带归因的故障，按关闭时间倒序后取每组最近一条
	var closedItems []entity.Incident
	_ = q.selectx(&closedItems, "SELECT * FROM incidents WHERE status = ? AND attribution <> '' ORDER BY closed_at DESC", "closed")
	latestOf := map[gkey]entity.Incident{}
	for _, it := range closedItems {
		var pid uint64
		if it.ProjectID != nil {
			pid = *it.ProjectID
		}
		k := gkey{pid, it.Category}
		if _, ok := latestOf[k]; !ok {
			latestOf[k] = it
		}
	}
	// 一次性取出分组涉及的故障明细并装饰，避免每组一次列表查询
	catSet := map[string]bool{}
	for _, k := range order {
		catSet[k.category] = true
	}
	var groupItems []entity.Incident
	if len(catSet) > 0 {
		cats := make([]string, 0, len(catSet))
		for c := range catSet {
			cats = append(cats, c)
		}
		if stmt, args, err := sqlx.In("SELECT * FROM incidents WHERE category IN (?) ORDER BY id DESC", cats); err == nil {
			_ = q.selectx(&groupItems, stmt, args...)
		}
	}
	decorated := q.DecorateIncidents(groupItems)
	rowByID := make(map[uint64]dto.IncidentRow, len(decorated))
	for _, r := range decorated {
		rowByID[r.ID] = r
	}
	itemsByKey := map[gkey][]dto.IncidentRow{}
	for _, it := range groupItems {
		var pid uint64
		if it.ProjectID != nil {
			pid = *it.ProjectID
		}
		k := gkey{pid, it.Category}
		itemsByKey[k] = append(itemsByKey[k], rowByID[it.ID])
	}

	out := make([]dto.IncidentGroup, 0, len(order))
	for _, k := range order {
		g := groups[k]
		g.Recurring = g.Count30 >= 3
		if latest, ok := latestOf[k]; ok {
			g.OpsResponsible = attrOps(latest.Attribution)
			g.LatestAttr = latest.Attribution
			g.LatestAttrName = attrName(latest.Attribution)
		}
		if g.Total > 1 && g.LastAt.After(g.FirstAt) {
			g.AvgGapDays = round1(g.LastAt.Sub(g.FirstAt).Hours() / 24 / float64(g.Total-1))
		}
		list := itemsByKey[k]
		if k.project == 0 {
			// 与原有语义保持一致：无项目分组展示该分类下全部故障
			list = list[:0:0]
			for _, it := range groupItems {
				if it.Category == k.category {
					list = append(list, rowByID[it.ID])
				}
			}
		}
		if len(list) > 200 {
			list = list[:200]
		}
		if list == nil {
			list = []dto.IncidentRow{}
		}
		g.Incidents = list
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count30 == out[j].Count30 {
			return out[i].Total > out[j].Total
		}
		return out[i].Count30 > out[j].Count30
	})
	return out
}

// ---------- 报表 ----------

// RawMetrics 是报表计算的原始计数，供报表页与日结共用。
// TaskDone 与 RespOK 为加权完成量：实际完成人 1.2、其他当班人 0.8、单人当班 1.0，
// 因此完成率可能超过 100%（封顶展示）或低于 100%。
type RawMetrics struct {
	TaskDue                                              int
	TaskDone                                             float64
	Missed                                               int
	IncTotal, IncP1, IncP2, IncP3, IncP4                 int
	RespSum, RespN                                       int
	RespOK                                               float64
	CloseSum, CloseN                                     int
	Expected, Actual, LeaveDays, BackupDays, VacancyDays int
	ImpTotal, ImpDone                                    int
	OpsInc                                               int
}

// 共担贡献权重：多人当班时实际完成人得高分权重，其他当班人较低；单人当班不乘系数。
const (
	kpiDoerWeight  = 1.2
	kpiOtherWeight = 0.8
)

// contribWeight 计算某成员对一次完成行为的贡献权重；doer 不在分组或未知时全员取中性 1.0。
func contribWeight(dimID, doerID uint64, group []uint64) float64 {
	if len(group) <= 1 || doerID == 0 {
		return 1.0
	}
	inGroup := false
	for _, id := range group {
		if id == doerID {
			inGroup = true
			break
		}
	}
	if !inGroup {
		return 1.0
	}
	if dimID == doerID {
		return kpiDoerWeight
	}
	return kpiOtherWeight
}

// parseOwnerIDs 解析 owner_ids JSON 数组，兼容历史数字数组与字符串数组；解析失败返回 nil。
func parseOwnerIDs(raw string) []uint64 {
	if raw == "" {
		return nil
	}
	var items []interface{}
	if json.Unmarshal([]byte(raw), &items) != nil {
		return nil
	}
	out := make([]uint64, 0, len(items))
	for _, it := range items {
		switch v := it.(type) {
		case float64:
			out = append(out, uint64(v))
		case string:
			if n, err := strconv.ParseUint(v, 10, 64); err == nil {
				out = append(out, n)
			}
		}
	}
	return out
}

// incidentOwnerGroup 返回一次故障的责任人分组：owner_ids 优先，回退 owner_id 单人。
func incidentOwnerGroup(it *entity.Incident) []uint64 {
	group := parseOwnerIDs(it.OwnerIDs)
	if len(group) == 0 {
		group = []uint64{it.OwnerID}
	}
	return group
}

// dayEntries 返回某日的当班记录：优先物化记录，缺失时回退实时投影。
func (src *ReportSource) dayEntries(date string) []ProjEntry {
	if es, ok := src.entries[date]; ok && len(es) > 0 {
		return es
	}
	return src.projection[date]
}

// dayChecked 返回某日的签到集合（user → shift → true）；当天无任何签到时返回 nil（历史日期按当班记录口径）。
func (src *ReportSource) dayChecked(date string) map[uint64]map[uint64]bool {
	return src.checkins[date]
}

// dutyGroupOf 返回某日实际在班的人员分组；无当班数据返回 nil。
func (src *ReportSource) dutyGroupOf(date string) []uint64 {
	group := make([]uint64, 0)
	for _, e := range src.dayEntries(date) {
		if e.Status == "normal" && e.UserID > 0 {
			group = append(group, e.UserID)
		}
	}
	if len(group) == 0 {
		return nil
	}
	return group
}

// ReportSource 汇总报表所需数据，一次加载供各维度复用。
type ReportSource struct {
	from, to, today string
	tasks           []entity.Task
	incidents       []entity.Incident
	improvements    []entity.Improvement
	leaves          map[uint64]entity.LeaveRequest
	projection      map[string][]ProjEntry
	opsAttr         map[string]bool
	// firstResp 故障单 → 首次跟进人（时间线上最早的 note 事件操作人），用于共担加权
	firstResp map[uint64]uint64
	// entries 物化当班记录（schedule_entries），出勤与当班分组的权威来源；缺失日期回退实时投影
	entries map[string][]ProjEntry
	// checkins 签到记录：date → user → shift → true；实到出勤依据
	checkins map[string]map[uint64]map[uint64]bool
}

// PrepareReportSource 加载区间内报表所需数据；withProjection 控制是否计算应然排班。
func (q *Queries) PrepareReportSource(from, to string, projectID uint64, withProjection bool) *ReportSource {
	src := &ReportSource{
		from: from, to: to, today: dateutil.Today(),
		leaves:     map[uint64]entity.LeaveRequest{},
		projection: map[string][]ProjEntry{},
		opsAttr:    map[string]bool{},
	}
	for code, d := range q.Repo.DictItems("attribution") {
		if attributionOps(d.Extra) {
			src.opsAttr[code] = true
		}
	}
	var tc conds
	tc.add("task_date BETWEEN ? AND ? AND task_date <= ?", from, to, src.today)
	if projectID > 0 {
		tc.add("project_id = ?", projectID)
	}
	_ = q.selectx(&src.tasks, "SELECT * FROM tasks"+tc.where(), tc.values()...)

	var ic conds
	ic.add("created_at >= ? AND created_at <= ?", from+" 00:00:00", to+" 23:59:59")
	if projectID > 0 {
		ic.add("project_id = ?", projectID)
	}
	_ = q.selectx(&src.incidents, "SELECT * FROM incidents"+ic.where(), ic.values()...)

	// 首次跟进人：按时间顺序扫 note 事件，每人每单取最早一条（系统事件无操作人，跳过）
	type respRow struct {
		IncidentID uint64    `db:"incident_id"`
		ActorID    *uint64   `db:"actor_id"`
		CreatedAt  time.Time `db:"created_at"`
	}
	var resps []respRow
	_ = q.selectx(&resps, "SELECT incident_id, actor_id, created_at FROM incident_timelines WHERE event_type = 'note' ORDER BY created_at")
	src.firstResp = make(map[uint64]uint64, len(src.incidents))
	for _, r := range resps {
		if r.ActorID == nil {
			continue
		}
		if _, ok := src.firstResp[r.IncidentID]; !ok {
			src.firstResp[r.IncidentID] = *r.ActorID
		}
	}

	var imc conds
	imc.add("deleted_at IS NULL")
	imc.add("submitted_at >= ? AND submitted_at <= ?", from+" 00:00:00", to+" 23:59:59")
	if projectID > 0 {
		imc.add("project_id = ?", projectID)
	}
	_ = q.selectx(&src.improvements, "SELECT * FROM improvements"+imc.where(), imc.values()...)

	var leaves []entity.LeaveRequest
	_ = q.selectx(&leaves, "SELECT * FROM leave_requests WHERE status = ? AND start_date <= ? AND end_date >= ?", "approved", to, from)
	for _, l := range leaves {
		src.leaves[l.ID] = l
	}

	// 物化当班记录：出勤与当班分组的权威来源；仅加载截至今天的日期
	src.entries = map[string][]ProjEntry{}
	end := to
	if end > src.today {
		end = src.today
	}
	if end >= from {
		var ses []entity.ScheduleEntry
		_ = q.selectx(&ses, "SELECT * FROM schedule_entries WHERE entry_date >= ? AND entry_date <= ?", from, end)
		for _, se := range ses {
			src.entries[se.EntryDate] = append(src.entries[se.EntryDate], ProjEntry{
				UserID: se.UserID, PlannedUserID: se.PlannedUserID, PlanID: se.PlanID, ShiftID: se.ShiftID,
				Status: se.Status, Source: se.Source, LeaveID: se.LeaveID, AdjustID: se.AdjustID,
			})
		}
	}

	// 签到记录：实到出勤依据
	src.checkins = map[string]map[uint64]map[uint64]bool{}
	var cks []entity.DutyCheckin
	_ = q.selectx(&cks, "SELECT checkin_date, user_id, shift_id FROM duty_checkins WHERE checkin_date >= ? AND checkin_date <= ?", from, to)
	for _, ck := range cks {
		m, ok := src.checkins[ck.CheckinDate]
		if !ok {
			m = map[uint64]map[uint64]bool{}
			src.checkins[ck.CheckinDate] = m
		}
		sm, ok := m[ck.UserID]
		if !ok {
			sm = map[uint64]bool{}
			m[ck.UserID] = sm
		}
		sm[ck.ShiftID] = true
	}

	if withProjection {
		end := to
		if src.today < end {
			end = src.today
		}
		if end >= from {
			if proj, err := q.ProjectionRange(from, end); err == nil {
				src.projection = proj
			}
		}
	}
	return src
}

// FilterProject 从已加载的数据源中筛出指定项目的数据（出勤/请假数据不区分项目）。
func (src *ReportSource) FilterProject(pid uint64) *ReportSource {
	out := *src
	out.tasks = make([]entity.Task, 0, len(src.tasks))
	for _, t := range src.tasks {
		if t.ProjectID != nil && *t.ProjectID == pid {
			out.tasks = append(out.tasks, t)
		}
	}
	out.incidents = make([]entity.Incident, 0, len(src.incidents))
	for _, it := range src.incidents {
		if it.ProjectID != nil && *it.ProjectID == pid {
			out.incidents = append(out.incidents, it)
		}
	}
	out.improvements = make([]entity.Improvement, 0, len(src.improvements))
	for _, im := range src.improvements {
		if im.ProjectID == pid {
			out.improvements = append(out.improvements, im)
		}
	}
	return &out
}

// BucketByDay 按日期把数据源分桶，供日结按天复用同一份请假/归因数据。
func (src *ReportSource) BucketByDay() map[string]*ReportSource {
	tasksByDate := make(map[string][]entity.Task, len(src.tasks))
	for _, t := range src.tasks {
		tasksByDate[t.TaskDate] = append(tasksByDate[t.TaskDate], t)
	}
	incByDate := make(map[string][]entity.Incident, len(src.incidents))
	for _, it := range src.incidents {
		d := it.CreatedAt.Format(dateutil.DateLayout)
		incByDate[d] = append(incByDate[d], it)
	}
	impByDate := make(map[string][]entity.Improvement, len(src.improvements))
	for _, im := range src.improvements {
		d := im.SubmittedAt.Format(dateutil.DateLayout)
		impByDate[d] = append(impByDate[d], im)
	}
	out := make(map[string]*ReportSource, len(dateutil.DaysBetween(src.from, src.to)))
	for _, d := range dateutil.DaysBetween(src.from, src.to) {
		out[d] = &ReportSource{
			from: d, to: d, today: src.today,
			tasks: tasksByDate[d], incidents: incByDate[d], improvements: impByDate[d],
			leaves:     src.leaves,
			projection: map[string][]ProjEntry{d: src.projection[d]},
			opsAttr:    src.opsAttr,
		}
	}
	return out
}

// Compute 在已加载的数据源上按日期区间与项目过滤计算指标，不再查库。
func (src *ReportSource) Compute(dimType string, dimID, projectID uint64, from, to string) RawMetrics {
	var m RawMetrics
	if from < src.from {
		from = src.from
	}
	if to > src.to {
		to = src.to
	}
	if to < from {
		return m
	}
	// 任务
	for _, t := range src.tasks {
		if t.TaskDate < from || t.TaskDate > to {
			continue
		}
		if projectID > 0 && (t.ProjectID == nil || *t.ProjectID != projectID) {
			continue
		}
		if t.Status == "cancelled" {
			continue
		}
		switch dimType {
		case "project":
			if t.ProjectID == nil || *t.ProjectID != dimID {
				continue
			}
		case "staff":
			// 当班共担：当日全部当班人共同承担任务应然/逾期，完成量按实际完成人加权
			group := src.dutyGroupOf(t.TaskDate)
			if group == nil {
				group = []uint64{t.OriginAssigneeID}
			}
			inGroup := false
			for _, id := range group {
				if id == dimID {
					inGroup = true
					break
				}
			}
			if !inGroup {
				continue
			}
		}
		m.TaskDue++
		if t.Status == "done" {
			if dimType == "staff" {
				group := src.dutyGroupOf(t.TaskDate)
				if group == nil {
					group = []uint64{t.OriginAssigneeID}
				}
				m.TaskDone += contribWeight(dimID, t.UpdatedBy, group)
			} else {
				m.TaskDone++
			}
		}
		if t.TaskDate < src.today && t.Status != "done" {
			m.Missed++
		}
	}
	// 故障
	for _, it := range src.incidents {
		d := it.CreatedAt.Format(dateutil.DateLayout)
		if d < from || d > to {
			continue
		}
		if projectID > 0 && (it.ProjectID == nil || *it.ProjectID != projectID) {
			continue
		}
		switch dimType {
		case "project":
			if it.ProjectID == nil || *it.ProjectID != dimID {
				continue
			}
		case "staff":
			// 责任共担：owner_ids 全员计入故障与响应，加权以首次跟进人为实际响应人
			group := incidentOwnerGroup(&it)
			inGroup := false
			for _, id := range group {
				if id == dimID {
					inGroup = true
					break
				}
			}
			if !inGroup {
				continue
			}
		}
		m.IncTotal++
		switch it.Level {
		case "P1":
			m.IncP1++
		case "P2":
			m.IncP2++
		case "P3":
			m.IncP3++
		case "P4":
			m.IncP4++
		}
		if it.ResponseMinutes != nil {
			m.RespSum += *it.ResponseMinutes
			m.RespN++
			if it.ResponseOK != nil && *it.ResponseOK {
				if dimType == "staff" {
					m.RespOK += contribWeight(dimID, src.firstResp[it.ID], incidentOwnerGroup(&it))
				} else {
					m.RespOK++
				}
			}
		}
		if it.CloseMinutes != nil {
			m.CloseSum += *it.CloseMinutes
			m.CloseN++
		}
		if src.opsAttr[it.Attribution] {
			m.OpsInc++
		}
	}
	// 改进
	for _, im := range src.improvements {
		d := im.SubmittedAt.Format(dateutil.DateLayout)
		if d < from || d > to {
			continue
		}
		if projectID > 0 && im.ProjectID != projectID {
			continue
		}
		switch dimType {
		case "project":
			if im.ProjectID != dimID {
				continue
			}
		case "staff":
			if im.SubmittedBy != dimID {
				continue
			}
		}
		m.ImpTotal++
		if im.Status == "verified" || im.Status == "closed" {
			m.ImpDone++
		}
	}
	// 出勤（仅全部/人员维度）
	// 应到 = 当班记录中计划人（planned_user）的班次数；实到 = 有签到记录的班次数。
	// 签到上线前的历史日期（当天无任何签到记录）回退旧口径：当班记录 status=normal 视为实到。
	if dimType != "project" {
		for _, d := range dateutil.DaysBetween(from, to) {
			if d > src.today {
				break
			}
			dayEntries := src.dayEntries(d)
			checked := src.dayChecked(d)
			for _, e := range dayEntries {
				planned := e.PlannedUserID
				if planned == 0 {
					planned = e.UserID
					if e.LeaveID != nil {
						if l, ok := src.leaves[*e.LeaveID]; ok {
							planned = l.UserID
						}
					}
				}
				isLeave := e.LeaveID != nil
				if dimType == "staff" && planned != dimID {
					// 非应到人（顶班/加派覆盖者）：实际签到则计入其实到
					if dimID == e.UserID && checked != nil && checked[dimID][e.ShiftID] {
						m.Actual++
					}
					continue
				}
				m.Expected++
				if isLeave {
					m.LeaveDays++
					if e.Source == "leave_backup" {
						m.BackupDays++
					}
				}
				attended := false
				if dimType == "staff" {
					if checked != nil {
						attended = checked[dimID][e.ShiftID]
					} else {
						attended = e.Status == "normal" && e.UserID == dimID
					}
				} else {
					attended = e.Status == "normal"
				}
				if attended {
					m.Actual++
				} else if e.Status == "unfilled" {
					m.VacancyDays++
				}
			}
		}
	}
	return m
}

// ToReportRow 将原始计数转换为报表行。
func (m RawMetrics) ToReportRow(key, name string) dto.ReportRow {
	row := dto.ReportRow{Key: key, Name: name, TaskDue: m.TaskDue, TaskDone: m.TaskDone, Missed: m.Missed,
		IncTotal: m.IncTotal, IncP1: m.IncP1, IncP2: m.IncP2, IncP3: m.IncP3, IncP4: m.IncP4,
		Expected: m.Expected, Actual: m.Actual, LeaveDays: m.LeaveDays, BackupDays: m.BackupDays,
		VacancyDays: m.VacancyDays, ImpTotal: m.ImpTotal, ImpDone: m.ImpDone, OpsInc: m.OpsInc}
	row.TaskRate = rateF(m.TaskDone, m.TaskDue)
	row.RespRate = rateF(m.RespOK, m.RespN)
	row.DutyRate = rate(m.Actual, m.Expected)
	row.ImpRate = rate(m.ImpDone, m.ImpTotal)
	if m.RespN > 0 {
		v := round1(float64(m.RespSum) / float64(m.RespN))
		row.AvgResponse = &v
	}
	if m.CloseN > 0 {
		v := round1(float64(m.CloseSum) / float64(m.CloseN))
		row.AvgClose = &v
	}
	return row
}

func rate(n, d int) *float64 {
	if d <= 0 {
		return nil
	}
	v := round1(float64(n) / float64(d) * 100)
	return &v
}

// rateF 加权完成量（分子可为小数）与应然量（分母）的比率。
func rateF(n float64, d int) *float64 {
	if d <= 0 {
		return nil
	}
	v := round1(n / float64(d) * 100)
	return &v
}

// Report 按维度返回报表行与合计。
func (q *Queries) Report(dim, from, to string, projectID uint64) (*dto.ReportResult, error) {
	if dim == "" {
		dim = "staff"
	}
	if from == "" {
		from = dateutil.AddDays(dateutil.Today(), -29)
	}
	if to == "" {
		to = dateutil.Today()
	}
	if to < from {
		return nil, apperr.BadRequest("结束日期不得早于开始日期")
	}
	res := &dto.ReportResult{Dim: dim, From: from, To: to}
	// 同一报表内的各维度共用一份数据，避免按人重复查库
	var src *ReportSource
	switch dim {
	case "staff":
		users := q.Repo.AllUsers()
		src = q.PrepareReportSource(from, to, projectID, true)
		for _, u := range users {
			if u.Role == "admin" {
				continue // 管理员不参与统计报表
			}
			m := src.Compute("staff", u.ID, 0, from, to)
			res.Rows = append(res.Rows, m.ToReportRow(idString(u.ID), u.Name))
		}
	case "project":
		projects := q.Repo.AllProjects()
		src = q.PrepareReportSource(from, to, 0, false)
		for _, pj := range projects {
			m := src.Compute("project", pj.ID, 0, from, to)
			res.Rows = append(res.Rows, m.ToReportRow(idString(pj.ID), pj.Name))
		}
	case "time":
		var rows []dto.ReportRow
		var err error
		src, rows, err = q.timeRows(from, to, projectID)
		if err != nil {
			return nil, err
		}
		res.Rows = rows
	default:
		return nil, apperr.BadRequest("统计维度不合法")
	}
	if res.Rows == nil {
		res.Rows = []dto.ReportRow{}
	}
	res.Summary = src.Compute("all", 0, 0, from, to).ToReportRow("all", "合计")
	return res, nil
}

// timeRows 按月汇总区间数据；返回已加载的数据源，供合计复用，避免重复查询。
func (q *Queries) timeRows(from, to string, projectID uint64) (*ReportSource, []dto.ReportRow, error) {
	var rows []dto.ReportRow
	// 整个区间只加载一次数据源，按月在内存中汇总
	src := q.PrepareReportSource(from, to, 0, true)
	cur := dateutil.MonthStart(from)
	for cur <= to {
		start := cur
		end := dateutil.MonthEnd(cur)
		if start < from {
			start = from
		}
		if end > to {
			end = to
		}
		m := src.Compute("all", 0, projectID, start, end)
		rows = append(rows, m.ToReportRow(cur[:7], cur[:7]))
		next := dateutil.Parse(dateutil.MonthEnd(cur)).AddDate(0, 0, 1)
		cur = next.Format(dateutil.DateLayout)
	}
	return src, rows, nil
}

// ---------- 趋势 ----------

// Trend 读取区间内已结算的日报趋势；complete 表示数据是否覆盖整段区间。
func (q *Queries) Trend(from, to string, projectID uint64) ([]dto.TrendPoint, bool) {
	dimType, dimID := "all", uint64(0)
	if projectID > 0 {
		dimType, dimID = "project", projectID
	}
	var rows []entity.ReportDailyStat
	_ = q.selectx(&rows, "SELECT * FROM report_daily_stats WHERE dim_type = ? AND dim_id = ? AND stat_date BETWEEN ? AND ? ORDER BY stat_date",
		dimType, idString(dimID), from, to)
	complete := len(rows) >= len(dateutil.DaysBetween(from, to))
	out := make([]dto.TrendPoint, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.TrendPoint{Date: r.StatDate, TaskRate: r.TaskRate, DutyRate: r.DutyRate,
			RespRate: r.RespRate, ImpRate: r.ImpRate, IncTotal: r.IncTotal, Missed: r.Missed, OnDuty: r.OnDuty})
	}
	return out, complete
}

// ---------- KPI ----------

// CurrentWeights 返回当前 KPI 权重配置；权重为相对系数，bonus_weight 为贡献加分百分比系数（100 = 1.00 倍）。
func (q *Queries) CurrentWeights() map[string]int {
	out := map[string]int{"task_rate": 30, "miss_rate": 20, "response_rate": 20, "improvement_rate": 15, "attendance_rate": 15, "bonus_weight": 100}
	if w, err := q.Repo.GetKPIWeight(); err == nil {
		out = map[string]int{"task_rate": w.TaskRate, "miss_rate": w.MissRate, "response_rate": w.ResponseRate,
			"improvement_rate": w.ImprovementRate, "attendance_rate": w.AttendanceRate, "bonus_weight": w.BonusWeight}
	}
	return out
}

// KPI 读取已结算的 KPI 排名；weights 由调用方提供，避免重复读取权重配置。
func (q *Queries) KPI(periodType, period string, projectID uint64, start, end string, weights map[string]int) *dto.KPIResult {
	var stats []entity.KPIPeriodStat
	_ = q.selectx(&stats, "SELECT * FROM kp_iperiod_stats WHERE period_type = ? AND period = ? AND project_id = ? ORDER BY total_score DESC",
		periodType, period, projectID)
	ids := []uint64{}
	for _, st := range stats {
		ids = append(ids, st.UserID)
	}
	briefs := q.Repo.UserBriefs(ids...)
	res := &dto.KPIResult{PeriodType: periodType, Period: period, PeriodStart: start, PeriodEnd: end,
		Weights: weights, Rows: []dto.KPIRow{}}
	for i, st := range stats {
		var raw map[string]float64
		var sc map[string]float64
		var w map[string]int
		_ = json.Unmarshal([]byte(st.RawJSON), &raw)
		_ = json.Unmarshal([]byte(st.ScoreJSON), &sc)
		_ = json.Unmarshal([]byte(st.WeightJSON), &w)
		scores := map[string]float64{}
		for k, v := range sc {
			scores[k] = math.Round(v)
		}
		if raw == nil {
			raw = map[string]float64{}
		}
		if w == nil {
			w = weights
		}
		res.Rows = append(res.Rows, dto.KPIRow{Rank: i + 1, User: briefs[st.UserID], ProjectID: st.ProjectID,
			Raw: raw, Scores: scores, Weights: w, TotalScore: round1(st.TotalScore), Bonus: round1(st.Bonus)})
	}
	return res
}

// KPIUserTrend 读取指定人员多个周期的 KPI 得分。
func (q *Queries) KPIUserTrend(periodType string, periods []string, userID uint64) []dto.KPIUnitTrend {
	out := []dto.KPIUnitTrend{}
	if len(periods) == 0 {
		return out
	}
	var stats []entity.KPIPeriodStat
	stmt, args, err := sqlx.In("SELECT * FROM kp_iperiod_stats WHERE period_type = ? AND period IN (?) AND project_id = 0 AND user_id = ?",
		periodType, periods, userID)
	if err != nil {
		return out
	}
	_ = q.selectx(&stats, stmt, args...)
	scoreByPeriod := make(map[string]float64, len(stats))
	for _, st := range stats {
		scoreByPeriod[st.Period] = round1(st.TotalScore)
	}
	for _, p := range periods {
		if score, ok := scoreByPeriod[p]; ok {
			out = append(out, dto.KPIUnitTrend{Period: p, Score: score})
		}
	}
	return out
}

// KPITrendPoints 读取多个周期的 KPI 走势；userID 为空时取团队平均。
func (q *Queries) KPITrendPoints(periodType string, periods []string, projectID, userID uint64) []dto.KPITrendPoint {
	out := []dto.KPITrendPoint{}
	byPeriod := map[string][]entity.KPIPeriodStat{}
	if len(periods) > 0 {
		stmt := "SELECT * FROM kp_iperiod_stats WHERE period_type = ? AND period IN (?) AND project_id = ?"
		args := []interface{}{periodType, periods, projectID}
		if userID > 0 {
			stmt += " AND user_id = ?"
			args = append(args, userID)
		}
		if query, qa, err := sqlx.In(stmt, args...); err == nil {
			var stats []entity.KPIPeriodStat
			_ = q.selectx(&stats, query, qa...)
			for _, st := range stats {
				byPeriod[st.Period] = append(byPeriod[st.Period], st)
			}
		}
	}
	for _, p := range periods {
		stats := byPeriod[p]
		point := dto.KPITrendPoint{Period: p}
		if len(stats) > 0 {
			var sum, bonus float64
			for _, st := range stats {
				sum += st.TotalScore
				bonus += st.Bonus
			}
			point.TotalScore = round1(sum / float64(len(stats)))
			point.Bonus = round1(bonus / float64(len(stats)))
		}
		out = append(out, point)
	}
	return out
}

// ---------- 统计运维 ----------

// StatMeta 返回结算概况：已结算天数、最新结算日、待处理脏区间（一次查询取回）。
func (q *Queries) StatMeta() *dto.StatMetaResult {
	var row struct {
		SettledDays   int64  `db:"settled_days"`
		LastSettled   string `db:"last_settled"`
		PendingRanges int64  `db:"pending_ranges"`
		FailedTotal   int64  `db:"failed_total"`
	}
	_ = q.getx(&row, `SELECT
		(SELECT COUNT(DISTINCT stat_date) FROM report_daily_stats) AS settled_days,
		(SELECT COALESCE(MAX(stat_date), '') FROM report_daily_stats) AS last_settled,
		(SELECT COUNT(*) FROM stat_dirty_ranges WHERE processed_at IS NULL) AS pending_ranges,
		(SELECT COUNT(*) FROM job_runs WHERE status = 'failed') AS failed_total`)
	return &dto.StatMetaResult{
		CaliberVersion: enum.CaliberVersion,
		SettledDays:    row.SettledDays,
		LastSettled:    row.LastSettled,
		PendingRanges:  row.PendingRanges,
		FailedTotal:    row.FailedTotal,
	}
}

// JobRunsLatest 返回每种后台任务的最新状态、调度计划与漏跑标记；从未执行过的任务也返回（id 为 0）。
func (q *Queries) JobRunsLatest() []dto.JobOverviewRow {
	now := time.Now()
	out := make([]dto.JobOverviewRow, 0, len(dto.JobPlans))
	for _, plan := range dto.JobPlans {
		row := dto.JobOverviewRow{
			JobRunRow: dto.JobRunRow{JobType: plan.JobType},
			Schedule:  plan.Schedule,
			NextRun:   plan.NextRunText(now),
		}
		if plan.IntervalMin == 0 {
			row.ExpectedBizDate = plan.Expected(now)
			row.BizDateOffset = plan.BizDateOffset
		}
		var run dto.JobRunRow
		if err := q.getx(&run, "SELECT * FROM job_runs WHERE job_type = ? ORDER BY id DESC LIMIT 1", plan.JobType); err == nil {
			row.JobRunRow = run
		}
		if plan.IntervalMin > 0 {
			var latest dto.JobRunRow
			var lastSuccess *time.Time
			if err := q.getx(&latest, "SELECT * FROM job_runs WHERE job_type = ? AND status = 'success' ORDER BY id DESC LIMIT 1", plan.JobType); err == nil {
				lastSuccess = latest.StartedAt
			}
			row.Missed = plan.MissedLatest(now, lastSuccess)
			out = append(out, row)
			continue
		}
		var successID uint64
		hasSuccess := q.getx(&successID, "SELECT id FROM job_runs WHERE job_type = ? AND biz_date = ? AND status = 'success' LIMIT 1",
			plan.JobType, plan.Expected(now)) == nil
		row.Missed = plan.Missed(now, hasSuccess)
		out = append(out, row)
	}
	return out
}

// JobRuns 分页查询后台任务执行记录；失败记录带错误信息与堆栈。
// JobRunList 分页返回每次执行的记录：每次调度执行一条，尝试次数为本次执行内的重试次数。
func (q *Queries) JobRunList(jobType, status string, page, size int) ([]dto.JobRunRow, int64) {
	var c conds
	if jobType != "" {
		c.add("job_type = ?", jobType)
	}
	if status != "" {
		c.add("status = ?", status)
	}
	where := c.where()
	var total int64
	_ = q.getx(&total, "SELECT COUNT(*) FROM job_runs"+where, c.values()...)
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	args := append(append([]interface{}{}, c.values()...), size, (page-1)*size)
	var out []dto.JobRunRow
	_ = q.selectx(&out, "SELECT * FROM job_runs"+where+" ORDER BY id DESC LIMIT ? OFFSET ?", args...)
	if out == nil {
		out = []dto.JobRunRow{}
	}
	return out, total
}

// JobRunAttempts 返回某次执行的逐次尝试明细，按尝试序号升序。
func (q *Queries) JobRunAttempts(runID uint64) []dto.JobRunAttemptRow {
	var out []dto.JobRunAttemptRow
	_ = q.selectx(&out, "SELECT * FROM job_run_attempts WHERE run_id = ? ORDER BY attempt", runID)
	if out == nil {
		out = []dto.JobRunAttemptRow{}
	}
	return out
}

// DirtyRanges 查询待处理/已处理的统计脏区间。
func (q *Queries) DirtyRanges(pendingOnly bool) []dto.StatDirtyRangeRow {
	var c conds
	if pendingOnly {
		c.add("processed_at IS NULL")
	}
	var out []dto.StatDirtyRangeRow
	_ = q.selectx(&out, "SELECT * FROM stat_dirty_ranges"+c.where()+" ORDER BY id DESC LIMIT 100", c.values()...)
	if out == nil {
		out = []dto.StatDirtyRangeRow{}
	}
	return out
}
