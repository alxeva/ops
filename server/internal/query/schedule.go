package query

import (
	"sort"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
)

// ---------- 排班计划 ----------

// ListPlans 读取全部排班计划并补齐人员、班次与生效状态。
func (q *Queries) ListPlans() []dto.PlanRow {
	var plans []entity.SchedulePlan
	_ = q.selectx(&plans, "SELECT * FROM schedule_plans WHERE deleted_at IS NULL ORDER BY id")
	users := q.Repo.UserBriefs(planMemberIDs(plans)...)
	shifts := q.Repo.ShiftMap()
	today := dateutil.Today()
	out := make([]dto.PlanRow, 0, len(plans))
	for _, p := range plans {
		members := make([]dto.UserBrief, 0, len(p.MemberIDs()))
		for _, id := range p.MemberIDs() {
			if u, ok := users[id]; ok {
				members = append(members, u)
			}
		}
		row := dto.PlanRow{SchedulePlan: p, Users: members, Shift: shifts[p.ShiftID]}
		if len(members) > 0 {
			row.User = members[0]
		}
		switch {
		case !p.Enabled:
			row.State, row.StateText = "disabled", "已停用"
		case p.StartDate > today:
			row.State, row.StateText = "pending", "未生效"
		case p.EndDate != "" && p.EndDate < today:
			row.State, row.StateText = "expired", "已过期"
		default:
			row.State, row.StateText = "active", "生效中"
		}
		out = append(out, row)
	}
	return out
}

func planMemberIDs(plans []entity.SchedulePlan) []uint64 {
	seen := map[uint64]bool{}
	var out []uint64
	for _, p := range plans {
		for _, id := range p.MemberIDs() {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// ---------- 投影 ----------

// ProjEntry 是某日应然排班的一条投影记录。
type ProjEntry struct {
	UserID        uint64
	PlannedUserID uint64 // 物化记录中的计划人（应到人）；实时投影为 0，由出勤统计按请假关系解析
	PlanID        *uint64
	ShiftID       uint64
	Status        string
	Source        string
	LeaveID       *uint64
	AdjustID      *uint64
	AdjustNote    string
}

// projInputs 投影所需的原始数据，按日期区间一次加载后复用。
type projInputs struct {
	plans    []entity.SchedulePlan
	holidays []entity.Holiday
	adjusts  []entity.DutyAdjustment
	leaves   []entity.LeaveRequest
	backups  []entity.LeaveBackup
}

func (q *Queries) loadProjInputs(from, to string) (*projInputs, error) {
	in := &projInputs{}
	if err := q.selectx(&in.plans,
		"SELECT * FROM schedule_plans WHERE enabled = ? AND deleted_at IS NULL ORDER BY id", true); err != nil {
		return nil, err
	}
	_ = q.selectx(&in.adjusts,
		"SELECT * FROM duty_adjustments WHERE adjust_date BETWEEN ? AND ? ORDER BY id", from, to)
	// 没有启用计划、也没有手工调班时不可能产生当班记录，跳过节假日/请假/顶班的查询
	if len(in.plans) == 0 && len(in.adjusts) == 0 {
		return in, nil
	}
	_ = q.selectx(&in.holidays,
		"SELECT * FROM holidays WHERE start_date <= ? AND end_date >= ? ORDER BY id", to, from)
	_ = q.selectx(&in.leaves, `SELECT * FROM leave_requests
		WHERE status IN ('approved', 'pending') AND start_date <= ? AND end_date >= ?`, to, from)
	_ = q.selectx(&in.backups,
		"SELECT * FROM leave_backups WHERE leave_date BETWEEN ? AND ?", from, to)
	return in, nil
}

// on 返回指定日期可用的计划、节假日、调班、请假与顶班数据。
func (in *projInputs) on(date string) ([]entity.SchedulePlan, string, bool, []entity.DutyAdjustment, []entity.LeaveRequest, []entity.LeaveBackup) {
	var plans []entity.SchedulePlan
	for _, p := range in.plans {
		if p.StartDate > date || (p.EndDate != "" && p.EndDate < date) {
			continue
		}
		plans = append(plans, p)
	}
	holidayName, isHoliday := "", false
	for _, h := range in.holidays {
		if h.StartDate <= date && h.EndDate >= date {
			holidayName, isHoliday = h.Name, true
			break
		}
	}
	var adjusts []entity.DutyAdjustment
	for _, a := range in.adjusts {
		if a.AdjustDate == date {
			adjusts = append(adjusts, a)
		}
	}
	var leaves []entity.LeaveRequest
	for _, l := range in.leaves {
		if l.StartDate <= date && l.EndDate >= date {
			leaves = append(leaves, l)
		}
	}
	var backups []entity.LeaveBackup
	for _, b := range in.backups {
		if b.LeaveDate == date {
			backups = append(backups, b)
		}
	}
	return plans, holidayName, isHoliday, adjusts, leaves, backups
}

// ProjectionRange 批量计算区间内每日的应然排班，避免逐日查库。
func (q *Queries) ProjectionRange(from, to string) (map[string][]ProjEntry, error) {
	in, err := q.loadProjInputs(from, to)
	if err != nil {
		return nil, err
	}
	out := map[string][]ProjEntry{}
	for _, d := range dateutil.DaysBetween(from, to) {
		out[d] = q.buildProjection(d, in)
	}
	return out, nil
}

// ProjectionFor 计算某日的应然排班（计划 + 调班 + 请假/顶班），不落库。
func (q *Queries) ProjectionFor(date string) ([]ProjEntry, error) {
	in, err := q.loadProjInputs(date, date)
	if err != nil {
		return nil, err
	}
	return q.buildProjection(date, in), nil
}

func (q *Queries) buildProjection(date string, in *projInputs) []ProjEntry {
	plans, holidayName, isHoliday, adjusts, leaves, backups := in.on(date)
	wd := dateutil.Weekday(date)
	_ = holidayName
	weekend := wd >= 6
	type key struct {
		user  uint64
		shift uint64
	}
	seen := map[key]bool{}
	var entries []ProjEntry
	for _, plan := range plans {
		if !plan.ActiveOn(date) {
			continue
		}
		if (plan.SkipHoliday && isHoliday) || (plan.SkipWeekend && weekend) {
			continue
		}
		pid := plan.ID
		for _, uid := range plan.MemberIDs() {
			k := key{uid, plan.ShiftID}
			if seen[k] {
				continue
			}
			seen[k] = true
			entries = append(entries, ProjEntry{UserID: uid, PlanID: &pid, ShiftID: plan.ShiftID, Status: "normal", Source: "plan"})
		}
	}

	// 手工调整
	for _, a := range adjusts {
		switch a.Action {
		case "remove":
			out := entries[:0]
			for _, e := range entries {
				if e.ShiftID == a.ShiftID && (a.FromUserID == nil || e.UserID == *a.FromUserID) {
					continue
				}
				out = append(out, e)
			}
			entries = out
		case "swap":
			if a.FromUserID == nil || a.ToUserID == nil {
				continue
			}
			for i := range entries {
				if entries[i].ShiftID == a.ShiftID && entries[i].UserID == *a.FromUserID {
					entries[i].UserID = *a.ToUserID
					entries[i].Source = "manual"
					id := a.ID
					entries[i].AdjustID = &id
					entries[i].AdjustNote = "手工换班：" + a.Reason
				}
			}
		case "add":
			if a.ToUserID == nil {
				continue
			}
			// 判重必须基于当前条目：此前 swap/remove 已改变条目集合，seen 仍保留计划展开时的旧键
			dup := false
			for _, e := range entries {
				if e.UserID == *a.ToUserID && e.ShiftID == a.ShiftID {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			id := a.ID
			entries = append(entries, ProjEntry{UserID: *a.ToUserID, PlanID: a.PlanID, ShiftID: a.ShiftID,
				Status: "normal", Source: "manual", AdjustID: &id, AdjustNote: "手工加派：" + a.Reason})
		}
	}

	// 请假与顶班
	type lk struct {
		user  uint64
		shift uint64
	}
	leaveMap := map[lk]entity.LeaveRequest{}
	for _, l := range leaves {
		if l.Status == "approved" {
			leaveMap[lk{l.UserID, l.ShiftID}] = l
		}
	}
	backupMap := map[lk]uint64{}
	for _, b := range backups {
		backupMap[lk{b.LeaveID, b.ShiftID}] = b.BackupUserID
	}
	for i := range entries {
		k := lk{entries[i].UserID, entries[i].ShiftID}
		if l, ok := leaveMap[k]; ok {
			lid := l.ID
			entries[i].LeaveID = &lid
			if bu, has := backupMap[lk{l.ID, l.ShiftID}]; has && bu > 0 {
				entries[i].UserID = bu
				entries[i].Status = "normal"
				entries[i].Source = "leave_backup"
			} else {
				entries[i].Status = "unfilled"
				entries[i].Source = "leave_unfilled"
			}
		}
	}
	return entries
}

// TodayCheckin 返回当前用户当天的在班班次与签到状态（含班次名称与时间段）。
func (q *Queries) TodayCheckin(userID uint64, date string) []dto.CheckinShift {
	type row struct {
		ShiftID   uint64 `db:"shift_id"`
		Name      string `db:"name"`
		StartTime string `db:"start_time"`
		EndTime   string `db:"end_time"`
		Status    string `db:"status"`
	}
	var rows []row
	_ = q.selectx(&rows, `SELECT e.shift_id, COALESCE(s.name, '') AS name, COALESCE(s.start_time, '') AS start_time,
		COALESCE(s.end_time, '') AS end_time, e.status
		FROM schedule_entries e LEFT JOIN shifts s ON s.id = e.shift_id AND s.deleted_at IS NULL
		WHERE e.entry_date = ? AND e.user_id = ? ORDER BY COALESCE(s.start_time, '')`, date, userID)
	var cks []uint64
	_ = q.selectx(&cks, "SELECT shift_id FROM duty_checkins WHERE checkin_date = ? AND user_id = ?", date, userID)
	ckSet := map[uint64]bool{}
	for _, id := range cks {
		ckSet[id] = true
	}
	out := make([]dto.CheckinShift, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.CheckinShift{ShiftID: r.ShiftID, Name: r.Name, StartTime: r.StartTime,
			EndTime: r.EndTime, Status: r.Status, Checked: ckSet[r.ShiftID]})
	}
	return out
}

func (q *Queries) pendingLeavesOn(date string) map[[2]uint64]bool {
	var leaves []entity.LeaveRequest
	_ = q.selectx(&leaves,
		"SELECT * FROM leave_requests WHERE status = ? AND start_date <= ? AND end_date >= ?", "pending", date, date)
	out := map[[2]uint64]bool{}
	for _, l := range leaves {
		out[[2]uint64{l.UserID, l.ShiftID}] = true
	}
	return out
}

// ---------- 日历 ----------

var weekdayNames = []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}

// Calendar 读取一周排班日历：节假日、计划、当班记录、请假、调班一次加载。
func (q *Queries) Calendar(weekStart string, p principal.Principal) (*dto.CalendarResult, error) {
	if weekStart == "" {
		weekStart = dateutil.WeekStart(dateutil.Today())
	}
	weekStart = dateutil.WeekStart(weekStart)
	days := dateutil.DaysBetween(weekStart, dateutil.AddDays(weekStart, 6))
	today := dateutil.Today()
	res := &dto.CalendarResult{WeekStart: weekStart, WeekEnd: days[6], CanAdjust: p.IsManager()}
	// 本周节假日、计划、当班记录、请假、调班一次加载，避免逐日/逐条查库
	var weekHolidays []entity.Holiday
	_ = q.selectx(&weekHolidays, "SELECT * FROM holidays WHERE start_date <= ? AND end_date >= ?",
		days[6], weekStart)
	for i, d := range days {
		hn, h := "", false
		for _, ho := range weekHolidays {
			if ho.StartDate <= d && ho.EndDate >= d {
				hn, h = ho.Name, true
				break
			}
		}
		res.Days = append(res.Days, dto.CalendarDay{Date: d, Weekday: i + 1, Label: weekdayNames[i], IsToday: d == today,
			IsHoliday: h, HolidayName: hn, IsWeekend: i >= 5})
	}
	// 参与展示的人员
	var plans []entity.SchedulePlan
	_ = q.selectx(&plans, "SELECT * FROM schedule_plans WHERE deleted_at IS NULL")
	var entries []entity.ScheduleEntry
	_ = q.selectx(&entries, "SELECT * FROM schedule_entries WHERE entry_date BETWEEN ? AND ?",
		weekStart, days[6])
	// 本周顶班人一次加载：顶班人可能不在任何计划的成员里，必须纳入展示人员，否则简报缺失显示为空
	var backups []entity.LeaveBackup
	_ = q.selectx(&backups, "SELECT * FROM leave_backups WHERE leave_date BETWEEN ? AND ?", weekStart, days[6])
	// 本周当班调整一次加载：调出/调入人员可能不在任何计划的成员里，必须纳入展示人员，否则换班在日历上不可见
	var adjusts []entity.DutyAdjustment
	needAdjust := days[6] >= today
	for _, se := range entries {
		if se.AdjustID != nil {
			needAdjust = true
			break
		}
	}
	if needAdjust {
		_ = q.selectx(&adjusts,
			"SELECT * FROM duty_adjustments WHERE adjust_date BETWEEN ? AND ? ORDER BY id", weekStart, days[6])
	}
	adjustReason := map[uint64]string{}
	userSet := map[uint64]bool{}
	for _, pl := range plans {
		for _, uid := range pl.MemberIDs() {
			userSet[uid] = true
		}
	}
	for _, e := range entries {
		userSet[e.UserID] = true
		userSet[e.PlannedUserID] = true
	}
	for _, b := range backups {
		userSet[b.BackupUserID] = true
	}
	for _, a := range adjusts {
		adjustReason[a.ID] = a.Reason
		if a.FromUserID != nil {
			userSet[*a.FromUserID] = true
		}
		if a.ToUserID != nil {
			userSet[*a.ToUserID] = true
		}
	}
	ids := make([]uint64, 0, len(userSet))
	for id := range userSet {
		ids = append(ids, id)
	}
	briefs := q.Repo.UserBriefs(ids...)
	shifts := q.Repo.ShiftMap()
	// 本周请假一次加载：同时派生待批标记、请假人映射与未来投影输入。
	var weekLeaves []entity.LeaveRequest
	_ = q.selectx(&weekLeaves, "SELECT * FROM leave_requests WHERE start_date <= ? AND end_date >= ?",
		days[6], weekStart)
	pendingByDay := map[string]map[[2]uint64]bool{}
	leaveUser := map[uint64]uint64{}
	projLeaves := make([]entity.LeaveRequest, 0, len(weekLeaves))
	for _, l := range weekLeaves {
		leaveUser[l.ID] = l.UserID
		if l.Status != "approved" && l.Status != "pending" {
			continue
		}
		projLeaves = append(projLeaves, l)
		if l.Status != "pending" {
			continue
		}
		start, end := dateutil.Max(l.StartDate, weekStart), dateutil.Min(l.EndDate, days[6])
		if start > end {
			continue
		}
		for _, d := range dateutil.DaysBetween(start, end) {
			m := pendingByDay[d]
			if m == nil {
				m = map[[2]uint64]bool{}
				pendingByDay[d] = m
			}
			m[[2]uint64{l.UserID, l.ShiftID}] = true
		}
	}
	// 今天及未来日期由投影实时计算，避免依赖物化视图产生延迟；历史日期读取已物化的当班记录。
	projByDay := map[string][]ProjEntry{}
	if days[6] >= today {
		enabledPlans := make([]entity.SchedulePlan, 0, len(plans))
		for _, pl := range plans {
			if pl.Enabled {
				enabledPlans = append(enabledPlans, pl)
			}
		}
		// backups 已在前面随展示人员一起加载
		in := &projInputs{plans: enabledPlans, holidays: weekHolidays, adjusts: adjusts,
			leaves: projLeaves, backups: backups}
		for _, d := range days {
			if d < today {
				continue
			}
			projByDay[d] = q.buildProjection(d, in)
		}
	}
	// 历史日期展示物化记录；今天与未来展示实时投影
	type dayData struct {
		entries []dto.CalendarEntry
	}
	matrix := map[uint64][]dayData{}
	for i, d := range days {
		perUser := map[uint64][]dto.CalendarEntry{}
		if d < today {
			pending := pendingByDay[d]
			for _, se := range entries {
				if se.EntryDate != d {
					continue
				}
				ce := dto.CalendarEntry{Shift: shifts[se.ShiftID], User: briefs[se.UserID], Source: se.Source,
					Status: se.Status, LeaveID: se.LeaveID}
				if se.PlannedUserID != se.UserID {
					pb := briefs[se.PlannedUserID]
					ce.PlannedUser = &pb
				}
				if se.AdjustID != nil {
					ce.Adjusted = true
					ce.AdjustNote = adjustReason[*se.AdjustID]
				}
				if pending[[2]uint64{se.PlannedUserID, se.ShiftID}] {
					ce.PendingLeave = true
				}
				perUser[se.PlannedUserID] = append(perUser[se.PlannedUserID], ce)
				if se.UserID != se.PlannedUserID {
					perUser[se.UserID] = append(perUser[se.UserID], ce)
				}
			}
		} else {
			pending := pendingByDay[d]
			for _, pe := range projByDay[d] {
				ownerID := pe.UserID
				if pe.LeaveID != nil {
					if uid, ok := leaveUser[*pe.LeaveID]; ok {
						ownerID = uid
					}
				}
				ce := dto.CalendarEntry{Shift: shifts[pe.ShiftID], User: briefs[pe.UserID], Source: pe.Source,
					Status: pe.Status, LeaveID: pe.LeaveID}
				pb := briefs[ownerID]
				if ownerID != pe.UserID {
					ce.PlannedUser = &pb
				}
				ce.Adjusted = pe.AdjustID != nil
				ce.AdjustNote = pe.AdjustNote
				ce.PendingLeave = pending[[2]uint64{ownerID, pe.ShiftID}]
				perUser[ownerID] = append(perUser[ownerID], ce)
				if pe.UserID != ownerID {
					perUser[pe.UserID] = append(perUser[pe.UserID], ce)
				}
			}
		}
		for uid, es := range perUser {
			if len(matrix[uid]) <= i {
				matrix[uid] = append(matrix[uid], make([]dayData, i-len(matrix[uid])+1)...)
			}
			matrix[uid][i] = dayData{entries: es}
		}
	}
	// 排序行：班组、工号
	rows := make([]dto.CalendarRow, 0, len(ids))
	for _, uid := range ids {
		b, ok := briefs[uid]
		if !ok {
			continue
		}
		cells := make([]dto.CalendarCell, 0, 7)
		for i, d := range days {
			cell := dto.CalendarCell{Date: d}
			if i < len(matrix[uid]) {
				cell.Entries = sortCalendarEntries(matrix[uid][i].entries)
			}
			if cell.Entries == nil {
				cell.Entries = []dto.CalendarEntry{}
			}
			cells = append(cells, cell)
		}
		rows = append(rows, dto.CalendarRow{User: b, Cells: cells})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].User.Team != rows[j].User.Team {
			return rows[i].User.Team < rows[j].User.Team
		}
		return rows[i].User.EmpNo < rows[j].User.EmpNo
	})
	res.Rows = rows
	return res, nil
}

func sortCalendarEntries(es []dto.CalendarEntry) []dto.CalendarEntry {
	out := make([]dto.CalendarEntry, len(es))
	copy(out, es)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Shift.StartTime < out[j].Shift.StartTime })
	return out
}

// CellDetail 读取某人员某天的当班明细。
func (q *Queries) CellDetail(date string, userID uint64, p principal.Principal) (*dto.CellDetail, error) {
	if date == "" || userID == 0 {
		return nil, apperr.BadRequest("日期与人员不能为空")
	}
	detail := &dto.CellDetail{Date: date, CanAdjust: p.IsManager()}
	today := dateutil.Today()
	shifts := q.Repo.ShiftMap()
	pending := q.pendingLeavesOn(date)
	// idsFromSet 把人员集合转为切片。
	idsFromSet := func(set map[uint64]bool) []uint64 {
		ids := make([]uint64, 0, len(set))
		for id := range set {
			ids = append(ids, id)
		}
		return ids
	}
	if date <= today {
		var entries []entity.ScheduleEntry
		_ = q.selectx(&entries,
			"SELECT * FROM schedule_entries WHERE entry_date = ? AND (planned_user_id = ? OR user_id = ?)",
			date, userID, userID)
		adjIDs := []uint64{}
		idSet := map[uint64]bool{userID: true}
		for _, se := range entries {
			idSet[se.UserID] = true
			idSet[se.PlannedUserID] = true
			if se.AdjustID != nil {
				adjIDs = append(adjIDs, *se.AdjustID)
			}
		}
		// 调整记录一次批量取回，避免按条目逐条查库。
		adjMap := map[uint64]entity.DutyAdjustment{}
		if len(adjIDs) > 0 {
			if query, args, err := sqlx.In("SELECT * FROM duty_adjustments WHERE id IN (?)", adjIDs); err == nil {
				var adjs []entity.DutyAdjustment
				if err := q.selectx(&adjs, query, args...); err == nil {
					for _, adj := range adjs {
						adjMap[adj.ID] = adj
					}
				}
			}
		}
		// 请假单一次批量取回，填充起止日期与事由。
		hisLeaveMap := map[uint64]entity.LeaveRequest{}
		hisLeaveIDs := []uint64{}
		for _, se := range entries {
			if se.LeaveID != nil {
				hisLeaveIDs = append(hisLeaveIDs, *se.LeaveID)
			}
		}
		if len(hisLeaveIDs) > 0 {
			if query, args, err := sqlx.In("SELECT * FROM leave_requests WHERE id IN (?)", hisLeaveIDs); err == nil {
				var lvs []entity.LeaveRequest
				if err := q.selectx(&lvs, query, args...); err == nil {
					for _, lv := range lvs {
						hisLeaveMap[lv.ID] = lv
					}
				}
			}
		}
		// 顶班人与原计划人可能不在点击人之中，必须统一加载简报，否则名字显示为空
		briefs := q.Repo.UserBriefs(idsFromSet(idSet)...)
		detail.User = briefs[userID]
		for _, se := range entries {
			ce := dto.CalendarEntry{Shift: shifts[se.ShiftID], User: briefs[se.UserID], Source: se.Source, Status: se.Status, LeaveID: se.LeaveID}
			if se.LeaveID != nil {
				if lv, ok := hisLeaveMap[*se.LeaveID]; ok {
					ce.LeaveStart, ce.LeaveEnd, ce.LeaveReason = lv.StartDate, lv.EndDate, lv.Reason
				}
			}
			if se.PlannedUserID != se.UserID {
				pb := briefs[se.PlannedUserID]
				ce.PlannedUser = &pb
			}
			if se.AdjustID != nil {
				ce.Adjusted = true
				if adj, ok := adjMap[*se.AdjustID]; ok {
					ce.AdjustNote = adj.Reason
					detail.AdjustNote = adj.Reason
				}
			}
			ce.PendingLeave = pending[[2]uint64{se.PlannedUserID, se.ShiftID}]
			detail.Entries = append(detail.Entries, ce)
		}
	} else {
		proj, _ := q.ProjectionFor(date)
		// 请假单一次批量取回，避免按条目逐条查库。
		leaveIDs := []uint64{}
		for _, pe := range proj {
			if pe.LeaveID != nil {
				leaveIDs = append(leaveIDs, *pe.LeaveID)
			}
		}
		leaveMap := map[uint64]entity.LeaveRequest{}
		if len(leaveIDs) > 0 {
			if query, args, err := sqlx.In("SELECT * FROM leave_requests WHERE id IN (?)", leaveIDs); err == nil {
				var lvs []entity.LeaveRequest
				if err := q.selectx(&lvs, query, args...); err == nil {
					for _, lv := range lvs {
						leaveMap[lv.ID] = lv
					}
				}
			}
		}
		idSet := map[uint64]bool{userID: true}
		for _, pe := range proj {
			idSet[pe.UserID] = true
			if pe.LeaveID != nil {
				if lv, ok := leaveMap[*pe.LeaveID]; ok {
					idSet[lv.UserID] = true
				}
			}
		}
		// 顶班人与请假人可能不在点击人之中，必须统一加载简报，否则名字显示为空
		briefs := q.Repo.UserBriefs(idsFromSet(idSet)...)
		detail.User = briefs[userID]
		for _, pe := range proj {
			owner := pe.UserID
			if pe.LeaveID != nil {
				if lv, ok := leaveMap[*pe.LeaveID]; ok {
					owner = lv.UserID
				}
			}
			if owner != userID && pe.UserID != userID {
				continue
			}
			ce := dto.CalendarEntry{Shift: shifts[pe.ShiftID], User: briefs[pe.UserID], Source: pe.Source, Status: pe.Status, LeaveID: pe.LeaveID}
			if pe.LeaveID != nil {
				if lv, ok := leaveMap[*pe.LeaveID]; ok {
					ce.LeaveStart, ce.LeaveEnd, ce.LeaveReason = lv.StartDate, lv.EndDate, lv.Reason
				}
			}
			if owner != pe.UserID {
				pb := briefs[owner]
				ce.PlannedUser = &pb
			}
			ce.PendingLeave = pending[[2]uint64{owner, pe.ShiftID}]
			ce.Adjusted = pe.AdjustID != nil
			ce.AdjustNote = pe.AdjustNote
			detail.Entries = append(detail.Entries, ce)
		}
	}
	if detail.Entries == nil {
		detail.Entries = []dto.CalendarEntry{}
	}
	return detail, nil
}

// ---------- 历史、调班与节假日 ----------

// History 读取排班变更历史。
func (q *Queries) History(bizType string, limit int) []entity.ScheduleHistory {
	var out []entity.ScheduleHistory
	if limit <= 0 {
		limit = 50
	}
	if bizType != "" {
		_ = q.selectx(&out, "SELECT * FROM schedule_histories WHERE biz_type = ? ORDER BY id DESC LIMIT ?",
			bizType, limit)
		return out
	}
	_ = q.selectx(&out, "SELECT * FROM schedule_histories ORDER BY id DESC LIMIT ?", limit)
	return out
}

// Adjustments 读取调班记录。
func (q *Queries) Adjustments(date string) []entity.DutyAdjustment {
	var out []entity.DutyAdjustment
	if date != "" {
		_ = q.selectx(&out, "SELECT * FROM duty_adjustments WHERE adjust_date = ? ORDER BY id DESC LIMIT ?",
			date, 100)
		return out
	}
	_ = q.selectx(&out, "SELECT * FROM duty_adjustments ORDER BY id DESC LIMIT ?", 100)
	return out
}

// ListHolidays 读取全部节假日。
func (q *Queries) ListHolidays() []entity.Holiday {
	var out []entity.Holiday
	_ = q.selectx(&out, "SELECT * FROM holidays ORDER BY start_date DESC")
	return out
}
