package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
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

type ScheduleService struct {
	base
	Tasks     *TaskService
	Incidents *IncidentService

	// 自动签到当日去重缓存：user → 已处理日期
	checkinMu   sync.Mutex
	checkinDone map[uint64]string
}

func NewScheduleService(repo *repository.Repository) *ScheduleService {
	return &ScheduleService{base: base{repo: repo}, checkinDone: map[uint64]string{}}
}

// AutoCheckin 自动签到：为当天实际在班的班次写入签到记录（幂等）。
// 由中间件在用户发起任意已登录请求时异步触发，进程内按「人+日」去重避免重复查库。
func (s *ScheduleService) AutoCheckin(userID uint64) {
	s.autoCheckin(userID, "auto")
}

// CheckinToday 手动签到：与自动签到同口径，返回新增签到条数。
func (s *ScheduleService) CheckinToday(userID uint64) (int, error) {
	return s.autoCheckin(userID, "manual")
}

func (s *ScheduleService) autoCheckin(userID uint64, source string) (int, error) {
	today := dateutil.Today()
	if source == "auto" {
		s.checkinMu.Lock()
		if s.checkinDone[userID] == today {
			s.checkinMu.Unlock()
			return 0, nil
		}
		s.checkinMu.Unlock()
	}
	shifts, err := s.repo.TodayDutyShiftIDs(userID, today)
	if err != nil {
		return 0, err
	}
	n, err := s.repo.InsertCheckinsIgnore(today, userID, shifts, source, time.Now())
	if err != nil {
		return 0, err
	}
	if source == "auto" {
		s.checkinMu.Lock()
		s.checkinDone[userID] = today
		s.checkinMu.Unlock()
	}
	return n, nil
}

// clearCheckinCache 排班变动（调班/重建/排班计划修改）后清空自动签到去重缓存，
// 使受影响用户下一次请求重新补签。
func (s *ScheduleService) clearCheckinCache() {
	s.checkinMu.Lock()
	s.checkinDone = map[uint64]string{}
	s.checkinMu.Unlock()
}

type (
	PlanRow        = dto.PlanRow
	PlanInput      = dto.PlanInput
	PendingLeave   = dto.PendingLeave
	CalendarDay    = dto.CalendarDay
	CalendarEntry  = dto.CalendarEntry
	CalendarCell   = dto.CalendarCell
	CalendarRow    = dto.CalendarRow
	CalendarResult = dto.CalendarResult
	CellDetail     = dto.CellDetail
	AdjustInput    = dto.AdjustInput
	HolidayInput   = dto.HolidayInput
)

// projEntry 沿用 query 的投影记录，供其它 service 计算应然排班。
type projEntry = query.ProjEntry

func (s *ScheduleService) ListPlans() []PlanRow {
	return query.New(s.repo).ListPlans()
}

func (s *ScheduleService) SavePlan(p principal.Principal, in PlanInput) (uint64, error) {
	ids := make([]uint64, 0, len(in.UserIDs)+1)
	seen := map[uint64]bool{}
	for _, raw := range in.UserIDs {
		if id := parseID(raw); id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sid := parseID(in.ShiftID)
	if len(ids) == 0 || sid == 0 {
		return 0, apperr.BadRequest("人员与班次不能为空")
	}
	if in.StartDate == "" {
		in.StartDate = dateutil.Today()
	}
	if in.EndDate != "" && in.EndDate < in.StartDate {
		return 0, apperr.BadRequest("生效结束日期不得早于开始日期")
	}
	if in.Freq == "" {
		in.Freq = "weekly"
	}
	if in.Freq != "weekly" && in.Freq != "daily" {
		return 0, apperr.BadRequest("重复方式仅支持每周或每天")
	}
	// 间隔语义：daily=每 N 天，weekly=每 N 周；锚点为生效开始日期
	if in.Interval == 0 {
		in.Interval = 1
	}
	if in.Interval < 1 || in.Interval > 52 {
		return 0, apperr.BadRequest("重复间隔仅支持 1~52")
	}
	names := make(map[uint64]string, len(ids))
	for _, id := range ids {
		user, err := s.repo.FindUserByID(id)
		if err != nil || user.Status != "active" {
			return 0, apperr.BadRequest("排班人员不存在或已停用")
		}
		names[id] = user.Name
	}
	shift, err := s.repo.ShiftByID(sid)
	if err != nil {
		return 0, apperr.BadRequest("班次不存在")
	}
	weekdays := ""
	if in.Freq == "weekly" {
		if len(in.Weekdays) == 0 {
			return 0, apperr.BadRequest("每周重复需选择星期")
		}
		parts := make([]string, 0, len(in.Weekdays))
		for _, w := range in.Weekdays {
			if w < 1 || w > 7 {
				return 0, apperr.BadRequest("星期取值不合法")
			}
			parts = append(parts, strconv.Itoa(w))
		}
		weekdays = strings.Join(parts, ",")
	}
	name := in.Name
	if name == "" {
		if len(ids) == 1 {
			name = fmt.Sprintf("%s · %s", names[ids[0]], shift.Name)
		} else {
			name = fmt.Sprintf("%s · %d人", shift.Name, len(ids))
		}
	}
	if err := s.checkPlanConflicts(in.ID, ids, names, shift, in.StartDate, in.EndDate, in.Freq, weekdays, in.Interval); err != nil {
		return 0, err
	}
	rec := repository.PlanRecord{ID: in.ID, Name: name, UserIDs: ids, ShiftID: sid, Freq: in.Freq,
		Weekdays: weekdays, Interval: in.Interval, StartDate: in.StartDate, EndDate: in.EndDate, SkipHoliday: in.SkipHoliday,
		SkipWeekend: in.SkipWeekend,
		Enabled:     in.Enabled, OperatorID: p.UserID, Version: in.Version}
	var id uint64
	var oldStart, oldEnd string
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if in.ID == 0 {
			planID, err := s.repo.InsertPlanTx(tx, rec)
			if err != nil {
				return err
			}
			id = planID
			return s.auditTx(tx, p, "schedule.plan.create", "schedule_plan", uintToString(id), in)
		}
		plan, err := s.repo.PlanByIDTx(tx, in.ID)
		if err != nil {
			if dbx.IsNoRows(err) {
				return apperr.NotFound("排班计划不存在")
			}
			return err
		}
		if in.Version > 0 && plan.Version != in.Version {
			return apperr.VersionConflict("排班计划已被他人修改，请刷新后重试")
		}
		oldStart, oldEnd = plan.StartDate, plan.EndDate
		n, err := s.repo.UpdatePlanTx(tx, rec)
		if err != nil {
			return err
		}
		if in.Version > 0 && n == 0 {
			return apperr.VersionConflict("排班计划已被他人修改，请刷新后重试")
		}
		id = plan.ID
		return s.auditTx(tx, p, "schedule.plan.update", "schedule_plan", uintToString(id), in)
	})
	if err != nil {
		return 0, err
	}
	s.recordHistory(p, "plan", "修改排班计划", "", uintToString(id), name, "", in.Note)
	if in.ID == 0 {
		s.markStatDirty(rec.StartDate, rec.EndDate, "schedule_plan_create", "schedule_plan", id)
	} else {
		// 修改前后两个区间都会影响当班统计
		s.markStatDirty(oldStart, oldEnd, "schedule_plan_update", "schedule_plan", id)
		s.markStatDirty(rec.StartDate, rec.EndDate, "schedule_plan_update", "schedule_plan", id)
	}
	s.RefreshToday()
	return id, nil
}

// RefreshToday 立即重算当日当班记录并同步任务；失败仅记录日志，不阻断业务操作。
// RefreshToday 立即重算当天的当班记录并同步值班任务，返回影响的任务数。
func (s *ScheduleService) RefreshToday() (int, error) {
	today := dateutil.Today()
	n, err := s.MaterializeDay(today)
	if err != nil {
		svcLog.Warnf("当日当班物化失败 date=%s: %v", today, err)
		return n, err
	}
	if s.Tasks != nil {
		moved, err := s.Tasks.SyncDutyDate(today)
		if err != nil {
			svcLog.Warnf("当日任务同步失败 date=%s: %v", today, err)
			return n, err
		}
		n += moved
	}
	// 排班计划变更后，未闭合故障的责任人自动跟随当班人
	if s.Incidents != nil {
		if _, err := s.Incidents.SyncOwnersByDuty("排班计划变更"); err != nil {
			svcLog.Warnf("故障责任人同步失败: %v", err)
		}
	}
	s.clearCheckinCache()
	return n, nil
}

// checkPlanConflicts 校验计划成员在同一时间是否已被其他启用计划占用。
// 是否重合按实际排班日期判断，支持「每 x 天 / 每 x 周」后仍能正确识别冲突。
func (s *ScheduleService) checkPlanConflicts(selfID uint64, ids []uint64, names map[uint64]string, shift entity.Shift, start, end, freq, weekdays string, interval int) error {
	plans, err := s.repo.EnabledPlans()
	if err != nil {
		return err
	}
	shifts := s.repo.ShiftMap()
	self := entity.SchedulePlan{Freq: freq, Weekdays: weekdays, Interval: interval, StartDate: start, EndDate: end}
	selfWindows := shiftWindows(shift.StartTime, shift.EndTime)
	for _, p := range plans {
		if p.ID == selfID {
			continue
		}
		if !dateRangeOverlap(start, end, p.StartDate, p.EndDate) || !plansOverlap(self, p) {
			continue
		}
		other := shifts[p.ShiftID]
		if !windowsOverlap(selfWindows, shiftWindows(other.StartTime, other.EndTime)) {
			continue
		}
		for _, uid := range ids {
			if p.UserIDs.Contains(uid) {
				return apperr.BadRequest(fmt.Sprintf("%s 已排「%s」（%s %s-%s），与本次排班时间冲突",
					names[uid], p.Name, other.Name, other.StartTime, other.EndTime))
			}
		}
	}
	return nil
}

// plansOverlap 判断两个计划在生效区间内是否存在同一天都排班。
// 重复规则以生效开始日期为锚点周期出现，只需在重叠区间内逐日探测；
// 探测窗口限制为一年，覆盖 1~52 周间隔的常见取值。
func plansOverlap(a, b entity.SchedulePlan) bool {
	start := dateutil.Max(a.StartDate, b.StartDate)
	end := dateutil.Min(endOrMax(a.EndDate), endOrMax(b.EndDate))
	if limit := dateutil.AddDays(start, 366); end > limit {
		end = limit
	}
	for d := start; d <= end; d = dateutil.AddDays(d, 1) {
		if a.ActiveOn(d) && b.ActiveOn(d) {
			return true
		}
	}
	return false
}

// endOrMax 把空结束日期视为长期有效。
func endOrMax(end string) string {
	if end == "" {
		return "9999-12-31"
	}
	return end
}

// parseHM 把 HH:MM 解析为当天分钟数，非法值返回 -1。
func parseHM(v string) int {
	parts := strings.SplitN(v, ":", 2)
	if len(parts) != 2 {
		return -1
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return -1
	}
	return h*60 + m
}

// shiftWindows 把班次拆成当天分钟区间；跨天班次拆成两段。
func shiftWindows(start, end string) [][2]int {
	s, e := parseHM(start), parseHM(end)
	if s < 0 || e < 0 {
		return nil
	}
	if s == e {
		return [][2]int{{0, 1440}}
	}
	if e > s {
		return [][2]int{{s, e}}
	}
	return [][2]int{{s, 1440}, {0, e}}
}

// windowsOverlap 判断两组时间段是否存在重叠（端点相接不算重叠）。
func windowsOverlap(a, b [][2]int) bool {
	for _, x := range a {
		for _, y := range b {
			if x[0] < y[1] && y[0] < x[1] {
				return true
			}
		}
	}
	return false
}

// dateRangeOverlap 判断两个生效区间是否重叠，空结束日期表示长期有效。
func dateRangeOverlap(start1, end1, start2, end2 string) bool {
	if end1 == "" {
		end1 = "9999-12-31"
	}
	if end2 == "" {
		end2 = "9999-12-31"
	}
	return start1 <= end2 && start2 <= end1
}

func (s *ScheduleService) SetPlanStatus(p principal.Principal, id uint64, enabled bool) error {
	plan, err := s.repo.PlanByID(id)
	if err != nil {
		return apperr.NotFound("排班计划不存在")
	}
	if err := s.repo.SetPlanEnabled(id, enabled, time.Now()); err != nil {
		return err
	}
	s.audit(p, "schedule.plan.status", "schedule_plan", uintToString(id), map[string]bool{"enabled": enabled})
	s.recordHistory(p, "plan", "启停排班计划", "", uintToString(id), plan.Name, "", "")
	s.markStatDirty(plan.StartDate, plan.EndDate, "schedule_plan_status", "schedule_plan", id)
	s.RefreshToday()
	return nil
}

func (s *ScheduleService) DeletePlan(p principal.Principal, id uint64) error {
	plan, err := s.repo.PlanByID(id)
	if err != nil {
		return apperr.NotFound("排班计划不存在")
	}
	if err := s.repo.SoftDeletePlan(id, time.Now()); err != nil {
		return err
	}
	s.audit(p, "schedule.plan.delete", "schedule_plan", uintToString(id), nil)
	s.recordHistory(p, "plan", "删除排班计划", "", uintToString(id), plan.Name, "", "")
	s.markStatDirty(plan.StartDate, plan.EndDate, "schedule_plan_delete", "schedule_plan", id)
	// 计划删除后需要清掉它已物化的历史当班记录，否则日历仍会显示已删除计划的数据
	end := plan.EndDate
	today := dateutil.Today()
	if end == "" || end > today {
		end = today
	}
	if plan.StartDate <= end {
		if _, err := s.MaterializeRange(plan.StartDate, end); err != nil {
			svcLog.Warnf("删除排班计划后重算当班失败 plan=%d %s~%s: %v", id, plan.StartDate, end, err)
		}
	}
	s.RefreshToday()
	return nil
}

func (s *ScheduleService) recordHistory(p principal.Principal, bizType, action, bizDate, targetID, label, note, _ string) {
	_ = s.repo.AddHistory(p, bizType, action, bizDate, targetID, label, note)
}

func (s *ScheduleService) History(bizType string, limit int) []entity.ScheduleHistory {
	return query.New(s.repo).History(bizType, limit)
}

// ---------- 投影与物化 ----------

// projectionRange 批量计算区间内每日的应然排班，避免逐日查库。
func (s *ScheduleService) projectionRange(from, to string) (map[string][]projEntry, error) {
	return query.New(s.repo).ProjectionRange(from, to)
}

// projectionFor 计算某日的应然排班（计划 + 调班 + 请假/顶班），不落库。
func (s *ScheduleService) projectionFor(date string) ([]projEntry, error) {
	return query.New(s.repo).ProjectionFor(date)
}

// MaterializeDay 按业务日期物化当班记录；幂等，可重复执行。
func (s *ScheduleService) MaterializeDay(date string) (int, error) {
	if date > dateutil.Today() {
		return 0, apperr.Rule("不允许物化未来日期")
	}
	entries, err := s.projectionFor(date)
	if err != nil {
		return 0, err
	}
	return s.materialize(date, entries)
}

func (s *ScheduleService) materialize(date string, entries []projEntry) (int, error) {
	var affected int
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		existing, err := s.repo.EntriesByDateTx(tx, date)
		if err != nil {
			return err
		}
		// 请假记录一次加载，避免按条查询
		leaveIDs := make([]uint64, 0, len(entries))
		for _, e := range entries {
			if e.LeaveID != nil {
				leaveIDs = append(leaveIDs, *e.LeaveID)
			}
		}
		leaveOwner, err := s.repo.LeaveOwnersTx(tx, leaveIDs)
		if err != nil {
			return err
		}
		existMap := map[[2]uint64]entity.ScheduleEntry{}
		for _, e := range existing {
			existMap[[2]uint64{e.PlannedUserID, e.ShiftID}] = e
		}
		keep := map[[2]uint64]bool{}
		for _, e := range entries {
			// planned user 可能因顶班变化，唯一键使用 planned user
			planned := e.UserID
			if e.LeaveID != nil {
				if uid, ok := leaveOwner[*e.LeaveID]; ok {
					planned = uid
				}
			}
			plannedKey := [2]uint64{planned, e.ShiftID}
			keep[plannedKey] = true
			upd := repository.EntryUpdate{UserID: e.UserID, PlanID: e.PlanID, Source: e.Source,
				Status: e.Status, LeaveID: e.LeaveID, AdjustID: e.AdjustID, Now: time.Now()}
			if old, ok := existMap[plannedKey]; ok {
				if err := s.repo.UpdateScheduleEntryTx(tx, old.ID, upd); err != nil {
					return err
				}
			} else if err := s.repo.InsertScheduleEntryTx(tx, date, planned, e.ShiftID, upd); err != nil {
				return err
			}
			affected++
		}
		for _, old := range existing {
			if !keep[[2]uint64{old.PlannedUserID, old.ShiftID}] {
				if err := s.repo.DeleteScheduleEntryTx(tx, old.ID); err != nil {
					return err
				}
				affected++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// MaterializeRange 批量物化（供补跑与启动补偿）；区间排班输入只加载一次。
func (s *ScheduleService) MaterializeRange(start, end string) (int, error) {
	today := dateutil.Today()
	if end > today {
		end = today
	}
	if end < start {
		return 0, nil
	}
	projByDay, err := s.projectionRange(start, end)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, d := range dateutil.DaysBetween(start, end) {
		n, err := s.materialize(d, projByDay[d])
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

// MaterializeDates 物化指定的历史日期；相邻日期合并为区间，区间排班输入只加载一次。
func (s *ScheduleService) MaterializeDates(dates []string) int {
	today := dateutil.Today()
	sorted := append([]string(nil), dates...)
	sort.Strings(sorted)
	total := 0
	for i := 0; i < len(sorted); {
		start := sorted[i]
		j := i + 1
		if start > today {
			i = j
			continue
		}
		end := start
		for j < len(sorted) && sorted[j] == dateutil.AddDays(end, 1) {
			end = sorted[j]
			j++
		}
		if end > today {
			end = today
		}
		if n, err := s.MaterializeRange(start, end); err == nil {
			total += n
		}
		i = j
	}
	return total
}

// ---------- 日历 ----------

// Calendar 读取一周排班日历。
func (s *ScheduleService) Calendar(weekStart string, p principal.Principal) (*CalendarResult, error) {
	return query.New(s.repo).Calendar(weekStart, p)
}

// CellDetail 读取某人员某天的当班明细。
func (s *ScheduleService) CellDetail(date string, userID uint64, p principal.Principal) (*CellDetail, error) {
	return query.New(s.repo).CellDetail(date, userID, p)
}

// ---------- 调班 ----------

func (s *ScheduleService) Adjust(p principal.Principal, in AdjustInput) error {
	if !p.IsManager() {
		return apperr.Forbidden("仅主管或管理员可调整当班")
	}
	if in.Date == "" {
		in.Date = dateutil.Today()
	}
	if in.Date < dateutil.Today() {
		if !p.IsAdmin() || dateutil.AddDays(dateutil.Today(), -7) > in.Date {
			return apperr.Rule("历史日期仅管理员可调整，且限近 7 天")
		}
	}
	shiftID := parseID(in.ShiftID)
	fromID := parseID(in.FromUserID)
	toID := parseID(in.ToUserID)
	if shiftID == 0 {
		return apperr.BadRequest("请选择班次")
	}
	if strings.TrimSpace(in.Reason) == "" {
		return apperr.BadRequest("请填写调整原因")
	}
	switch in.Action {
	case "swap":
		if fromID == 0 || toID == 0 {
			return apperr.BadRequest("换班需指定原值班人与接替人")
		}
		if fromID == toID {
			return apperr.BadRequest("原值班人与接替人不能相同")
		}
	case "remove":
		if fromID == 0 {
			return apperr.BadRequest("请选择要取消的值班人")
		}
	case "add":
		if toID == 0 {
			return apperr.BadRequest("请选择加派人员")
		}
	default:
		return apperr.BadRequest("调整动作不合法")
	}
	if toID > 0 {
		user, err := s.repo.FindUserByID(toID)
		if err != nil || user.Status != "active" {
			return apperr.BadRequest("接替人员不存在或已停用")
		}
		if user.Role == "admin" {
			return apperr.BadRequest("调整后人员不能选择管理员账号")
		}
		// 同一天同一班次冲突校验
		proj, _ := s.projectionFor(in.Date)
		for _, pe := range proj {
			if pe.ShiftID == shiftID && pe.UserID == toID && pe.Status == "normal" {
				return apperr.Rule("接替人员当天该班次已有值班安排")
			}
		}
	}
	// 若为今天，确保已有物化记录再改
	if in.Date <= dateutil.Today() {
		if _, err := s.MaterializeDay(in.Date); err != nil {
			return err
		}
	}
	var id uint64
	err := s.tx(context.Background(), func(tx *sqlx.Tx) error {
		before, _ := s.repo.EntriesByDateShiftTx(tx, in.Date, shiftID)
		bs, _ := json.Marshal(before)
		var fromPtr, toPtr *uint64
		if fromID > 0 {
			fromPtr = &fromID
		}
		if toID > 0 {
			toPtr = &toID
		}
		adjID, err := s.repo.InsertAdjustmentTx(tx, entity.DutyAdjustment{
			AdjustDate: in.Date, Action: in.Action, ShiftID: shiftID, FromUserID: fromPtr, ToUserID: toPtr,
			Reason: in.Reason, BeforeSnapshot: string(bs), OperatorID: p.UserID,
		})
		if err != nil {
			return err
		}
		id = adjID
		return s.auditTx(tx, p, "schedule.adjust."+in.Action, "duty_adjustment", uintToString(id), in)
	})
	if err != nil {
		return err
	}
	// 未来日期的调整仅写调班记录，由排班投影实时生效；当天及历史才物化当班记录
	if in.Date <= dateutil.Today() {
		if _, err := s.MaterializeDay(in.Date); err != nil {
			return err
		}
		s.markStatDirty(in.Date, in.Date, "schedule_adjust", "duty_adjustment", id)
		if s.Tasks != nil {
			_, _ = s.Tasks.SyncDutyDate(in.Date)
		}
	}
	s.recordHistory(p, "adjust", "调整当班："+in.Action, in.Date, uintToString(id), in.Reason, in.Reason, "")
	// 手工调班后，未闭合故障的责任人自动跟随当班人
	if s.Incidents != nil {
		_, _ = s.Incidents.SyncOwnersByDuty("手工调班")
	}
	if in.Date == dateutil.Today() {
		s.clearCheckinCache()
	}
	return nil
}

func (s *ScheduleService) Adjustments(date string) []entity.DutyAdjustment {
	return query.New(s.repo).Adjustments(date)
}

// ---------- 节假日 ----------

func (s *ScheduleService) ListHolidays() []entity.Holiday {
	return query.New(s.repo).ListHolidays()
}

func (s *ScheduleService) SaveHoliday(p principal.Principal, in HolidayInput) error {
	if in.Name == "" || in.StartDate == "" || in.EndDate == "" {
		return apperr.BadRequest("节假日名称与起止日期不能为空")
	}
	if in.EndDate < in.StartDate {
		return apperr.BadRequest("结束日期不得早于开始日期")
	}
	if err := s.overlapCheck(in); err != nil {
		return err
	}
	var oldStart, oldEnd string
	holidayID := in.ID
	if in.ID == 0 {
		id, err := s.repo.InsertHoliday(repository.HolidayRecord{Name: in.Name, StartDate: in.StartDate,
			EndDate: in.EndDate, Operator: p.UserID})
		if err != nil {
			return err
		}
		holidayID = id
		s.audit(p, "holiday.create", "holiday", uintToString(id), in)
	} else {
		h, err := s.repo.HolidayByID(in.ID)
		if err != nil {
			if dbx.IsNoRows(err) {
				return apperr.NotFound("节假日不存在")
			}
			return err
		}
		if in.Version > 0 && h.Version != in.Version {
			return apperr.VersionConflict("节假日已被修改，请刷新后重试")
		}
		oldStart, oldEnd = h.StartDate, h.EndDate
		n, err := s.repo.UpdateHoliday(repository.HolidayRecord{ID: in.ID, Name: in.Name, StartDate: in.StartDate,
			EndDate: in.EndDate, Operator: p.UserID}, in.Version)
		if err != nil {
			return err
		}
		if in.Version > 0 && n == 0 {
			return apperr.VersionConflict("节假日已被修改，请刷新后重试")
		}
		s.audit(p, "holiday.update", "holiday", uintToString(in.ID), in)
	}
	s.markStatDirty(oldStart, oldEnd, "holiday_update", "holiday", holidayID)
	s.markStatDirty(in.StartDate, in.EndDate, "holiday_save", "holiday", holidayID)
	s.RefreshToday()
	return nil
}

func (s *ScheduleService) overlapCheck(in HolidayInput) error {
	items, err := s.repo.OverlappingHolidays(in.ID, in.StartDate, in.EndDate)
	if err != nil {
		return err
	}
	for _, h := range items {
		if in.StartDate <= h.EndDate && in.EndDate >= h.StartDate {
			return apperr.Rulef("与已有节假日「%s」时间重叠", h.Name)
		}
	}
	return nil
}

func (s *ScheduleService) DeleteHoliday(p principal.Principal, id uint64) error {
	h, err := s.repo.HolidayByID(id)
	if err != nil {
		if dbx.IsNoRows(err) {
			return apperr.NotFound("节假日不存在")
		}
		return err
	}
	if err := s.repo.DeleteHoliday(id); err != nil {
		return err
	}
	s.audit(p, "holiday.delete", "holiday", uintToString(id), nil)
	s.markStatDirty(h.StartDate, h.EndDate, "holiday_delete", "holiday", id)
	return nil
}

// ---------- 当班统计辅助 ----------

// ExpectedDuty 返回某日期望当班人次（用于出勤率），可按人员/项目过滤。
func (s *ScheduleService) ExpectedDuty(date string) []projEntry {
	proj, _ := s.projectionFor(date)
	return proj
}
