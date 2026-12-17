package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type (
	DashMetrics       = dto.DashMetrics
	DashPerson        = dto.DashPerson
	DashShift         = dto.DashShift
	DashboardResult   = dto.DashboardResult
	OverviewMetrics   = dto.OverviewMetrics
	CategoryStat      = dto.CategoryStat
	IncidentGroup     = dto.IncidentGroup
	AttributionStat   = dto.AttributionStat
	AttributionResult = dto.AttributionResult
	ReportRow         = dto.ReportRow
	ReportResult      = dto.ReportResult
	TrendPoint        = dto.TrendPoint
	KPIRow            = dto.KPIRow
	KPIResult         = dto.KPIResult
	KPIUserDetail     = dto.KPIUserDetail
	KPIUnitTrend      = dto.KPIUnitTrend
	KPITrendPoint     = dto.KPITrendPoint
)

type AnalyticsService struct {
	base
	Sched     *ScheduleService
	Tasks     *TaskService
	Incidents *IncidentService
	Leaves    *LeaveService
	Imps      *ImprovementService
	Projects  *ProjectService
	Q         *query.Queries

	kpiMu        sync.Mutex
	kpiSettledAt map[string]time.Time
	kpiSettling  map[string]bool
	kpiWeights   map[string]int
	kpiWeightsAt time.Time
}

func NewAnalyticsService(repo *repository.Repository) *AnalyticsService {
	return &AnalyticsService{base: base{repo: repo}, Q: query.New(repo)}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// ---------- 值班台 ----------

// Dashboard 组合首屏所需的六类数据；当天未排班时先物化再取一次。
func (s *AnalyticsService) Dashboard(p principal.Principal) (*DashboardResult, error) {
	today := dateutil.Today()
	res := &DashboardResult{Date: today, CanApprove: p.IsManager(), PendingImps: []ImprovementRow{}}
	res.Shifts, res.Metrics.OnDuty = s.dashSchedule(today)
	res.Projects = s.Q.DashboardProjects(6)

	tasks, myTotal := s.Q.DashboardMine(p, today, 8)
	res.MyTasks = tasks
	res.Metrics.MyTasks = int(myTotal)

	res.OpenIncidents, res.Metrics.OpenIncidents, res.Metrics.HasP1, res.Reminders = s.Q.DashIncidents()

	pending, recent, leavesTotal := s.Q.DashLeaves(p)
	res.PendingLeaves, res.RecentLeaves = pending, recent

	var impsTotal int64
	if p.IsManager() {
		res.PendingImps, impsTotal = s.Q.ListPendingImprovements(3)
	}
	if p.IsManager() {
		res.Metrics.PendingApprovals = int(leavesTotal + impsTotal)
	}
	return res, nil
}

func (s *AnalyticsService) dashSchedule(today string) ([]DashShift, int) {
	shifts, onDuty, empty := s.Q.DashSchedule(today)
	if empty && s.Sched != nil {
		if n, err := s.Sched.MaterializeDay(today); err == nil && n > 0 {
			shifts, onDuty, _ = s.Q.DashSchedule(today)
		}
	}
	return shifts, onDuty
}

// Overview 导航角标计数（读取侧）。
func (s *AnalyticsService) Overview(p principal.Principal) *OverviewMetrics {
	return s.Q.Overview(p)
}

// ---------- 趋势 ----------

// Trend 读取趋势；数据不完整时先结算再重取。
func (s *AnalyticsService) Trend(from, to string, projectID uint64) ([]TrendPoint, error) {
	if from == "" {
		from = dateutil.AddDays(dateutil.Today(), -29)
	}
	if to == "" {
		to = dateutil.Today()
	}
	points, complete := s.Q.Trend(from, to, projectID)
	if !complete {
		if err := s.settleRange(from, to); err != nil {
			return nil, err
		}
		points, _ = s.Q.Trend(from, to, projectID)
	}
	return points, nil
}

// ---------- 日结 ----------

func fingerprint(v interface{}) string {
	bs, _ := json.Marshal(v)
	sum := sha256.Sum256(bs)
	return hex.EncodeToString(sum[:8])
}

type statDim struct {
	typ string
	id  uint64
}

// SettleDay 日结单日；内部统一走区间批量结算。
func (s *AnalyticsService) SettleDay(date string) error {
	return s.settleRange(date, date)
}

// SettleRange 日结区间；一次加载数据源、一次读取已有统计，避免按天/按人循环查库。
func (s *AnalyticsService) SettleRange(from, to string) error {
	return s.settleRange(from, to)
}

func (s *AnalyticsService) settleRange(from, to string) error {
	if from == "" {
		from = dateutil.Today()
	}
	if to == "" {
		to = dateutil.Today()
	}
	// 日期必须能按 YYYY-MM-DD 解析并还原一致，否则 dateutil.Parse 会得到零值时间，
	// DaysBetween 从 0001-01-01 起生成全量历史区间，向 report_daily_stats 灌入数百万垃圾行
	if dateutil.Format(dateutil.Parse(from)) != from || dateutil.Format(dateutil.Parse(to)) != to {
		return apperr.BadRequest(fmt.Sprintf("结算区间日期格式不合法: %s ~ %s", from, to))
	}
	today := dateutil.Today()
	if from > today {
		return nil
	}
	if to > today {
		to = today
	}
	if to < from {
		return nil
	}

	projects := s.repo.AllProjects()
	users := s.repo.AllUsers()
	dims := make([]statDim, 0, len(projects)+len(users)+1)
	dims = append(dims, statDim{"all", 0})
	for _, p := range projects {
		dims = append(dims, statDim{"project", p.ID})
	}
	for _, u := range users {
		if u.Role == "admin" {
			continue // 管理员不参与统计报表，不生成 staff 维度结算
		}
		dims = append(dims, statDim{"staff", u.ID})
	}

	src := s.Q.PrepareReportSource(from, to, 0, true)
	// 按日期分桶，避免每个维度都全量扫描区间数据
	byDay := src.BucketByDay()

	existing, err := s.repo.ReportStatsBetween(from, to)
	if err != nil {
		return err
	}
	existMap := make(map[string]entity.ReportDailyStat, len(existing))
	for _, st := range existing {
		existMap[st.StatDate+"|"+st.DimType+"|"+st.DimID] = st
	}

	var creates []entity.ReportDailyStat
	var updates []repository.ReportStatUpdate
	now := time.Now()
	for _, d := range dateutil.DaysBetween(from, to) {
		sub := byDay[d]
		for _, dim := range dims {
			m := sub.Compute(dim.typ, dim.id, 0, d, d)
			row := m.ToReportRow(uintToString(dim.id), "")
			fp := fingerprint(row)
			metrics, _ := json.Marshal(row)
			key := d + "|" + dim.typ + "|" + uintToString(dim.id)
			old, ok := existMap[key]
			if !ok {
				creates = append(creates, entity.ReportDailyStat{StatDate: d, DimType: dim.typ, DimID: uintToString(dim.id),
					Metrics: string(metrics), TaskRate: row.TaskRate, DutyRate: row.DutyRate, RespRate: row.RespRate,
					ImpRate: row.ImpRate, IncTotal: row.IncTotal, Missed: row.Missed,
					Fingerprint: fp, CaliberVersion: "v1", RecalcCount: 0, ComputedAt: now})
				continue
			}
			if old.Fingerprint == fp {
				continue
			}
			updates = append(updates, repository.ReportStatUpdate{ID: old.ID, Metrics: string(metrics), Fingerprint: fp,
				RecalcCount: old.RecalcCount + 1, Row: row})
		}
	}
	if err := s.repo.BatchUpdateReportStats(updates, now); err != nil {
		return err
	}
	return s.repo.BatchInsertReportStats(creates)
}

// HasPendingDirty 是否存在待处理的脏区间；用于调度器空闲时避免无谓的抢锁与扫描。
func (s *AnalyticsService) HasPendingDirty() bool {
	return s.repo.HasPendingDirty()
}

func (s *AnalyticsService) ProcessDirty() (int, error) {
	ranges, err := s.repo.PendingDirtyRanges(50)
	if err != nil {
		return 0, err
	}
	dates := map[string]bool{}
	for _, r := range ranges {
		for _, d := range dateutil.DaysBetween(r.StartDate, r.EndDate) {
			dates[d] = true
		}
	}
	// 汇总为连续区间后批量结算，避免按天重复建连、重复加载数据源
	sorted := make([]string, 0, len(dates))
	for d := range dates {
		sorted = append(sorted, d)
	}
	sort.Strings(sorted)
	count := 0
	for i := 0; i < len(sorted); {
		start := sorted[i]
		end := start
		j := i + 1
		for j < len(sorted) && sorted[j] == dateutil.AddDays(end, 1) {
			end = sorted[j]
			j++
		}
		if err := s.settleRange(start, end); err != nil {
			return count, err
		}
		count += j - i
		i = j
	}
	if len(ranges) > 0 {
		ids := make([]uint64, 0, len(ranges))
		for _, r := range ranges {
			ids = append(ids, r.ID)
		}
		_ = s.repo.MarkDirtyProcessed(ids, time.Now())
	}
	return count, nil
}

// ---------- KPI ----------

func periodRange(periodType, period string) (string, string, error) {
	switch periodType {
	case "month":
		if len(period) != 7 {
			return "", "", apperr.BadRequest("月份格式应为 YYYY-MM")
		}
		return period + "-01", dateutil.MonthEnd(period + "-01"), nil
	case "quarter":
		if len(period) != 7 || period[4] != '-' || period[5] != 'Q' {
			return "", "", apperr.BadRequest("季度格式应为 YYYY-Qn")
		}
		year := period[:4]
		q := int(period[6] - '0')
		if q < 1 || q > 4 {
			return "", "", apperr.BadRequest("季度取值不合法")
		}
		start := fmt.Sprintf("%s-%02d-01", year, (q-1)*3+1)
		endMonth := fmt.Sprintf("%s-%02d-01", year, q*3)
		return start, dateutil.MonthEnd(endMonth), nil
	case "year":
		if len(period) != 4 {
			return "", "", apperr.BadRequest("年份格式应为 YYYY")
		}
		return period + "-01-01", period + "-12-31", nil
	}
	return "", "", apperr.BadRequest("周期类型不合法")
}

// periodOfDate 将业务日期（YYYY-MM-DD）映射为周期标识。
func periodOfDate(periodType, date string) string {
	if len(date) < 10 {
		return ""
	}
	switch periodType {
	case "quarter":
		month := int(date[5]-'0')*10 + int(date[6]-'0')
		return fmt.Sprintf("%s-Q%d", date[:4], (month-1)/3+1)
	case "year":
		return date[:4]
	}
	return date[:7]
}

func (s *AnalyticsService) KPI(periodType, period string, projectID uint64) (*KPIResult, error) {
	if periodType == "" {
		periodType = "month"
	}
	if period == "" {
		period = dateutil.Today()[:7]
	}
	start, end, err := periodRange(periodType, period)
	if err != nil {
		return nil, err
	}
	// 首次查询会同步结算保证有数据；历史周期直接读取，当前周期后台刷新
	s.refreshKPIScope(periodType, period, projectID)
	return s.Q.KPI(periodType, period, projectID, start, end, s.currentWeights()), nil
}

// currentWeights 缓存 KPI 权重，避免一次请求内多处重复查库；权重变更时清空缓存。
func (s *AnalyticsService) currentWeights() map[string]int {
	s.kpiMu.Lock()
	defer s.kpiMu.Unlock()
	if s.kpiWeights != nil && time.Since(s.kpiWeightsAt) < time.Minute {
		return s.kpiWeights
	}
	weights := s.Q.CurrentWeights()
	s.kpiWeights = weights
	s.kpiWeightsAt = time.Now()
	return weights
}

func (s *AnalyticsService) SettleKPIPeriod(periodType, period string) error {
	return s.SettleKPIPeriods(periodType, []string{period})
}

// SettleKPIPeriods 提前结算多个周期（含全部项目维度），供 T+1 定时任务使用。
func (s *AnalyticsService) SettleKPIPeriods(periodType string, periods []string) error {
	projects := []uint64{0}
	for _, p := range s.repo.AllProjects() {
		projects = append(projects, p.ID)
	}
	return s.settleKPIPeriods(periodType, periods, projects)
}

// refreshKPIScope 按需结算单个周期，见 refreshKPIScopes。
func (s *AnalyticsService) refreshKPIScope(periodType, period string, projectID uint64) {
	s.refreshKPIScopes(periodType, []string{period}, projectID)
}

// InvalidateKPICache 清空页面结算缓存与权重缓存，权重等配置变更后立即生效。
func (s *AnalyticsService) InvalidateKPICache() {
	s.kpiMu.Lock()
	s.kpiSettledAt = map[string]time.Time{}
	s.kpiSettling = map[string]bool{}
	s.kpiWeights = nil
	s.kpiMu.Unlock()
}

// refreshKPIScopes 按需结算多个周期：历史周期由 T+1 任务提前结算，页面只读取；
// 当前周期已有结果时后台刷新，不阻塞请求；仅缺失数据或权重变更时同步补算。
func (s *AnalyticsService) refreshKPIScopes(periodType string, periods []string, projectID uint64) {
	if len(periods) == 0 {
		return
	}
	now := time.Now()
	cur := currentPeriod(periodType)
	weightsJSON, _ := json.Marshal(s.currentWeights())
	expectedCaliber := kpiCaliberVersion + "|" + string(weightsJSON)

	// 各周期是否已按当前口径与权重结算，一次查出
	settledCalibers := s.repo.KPIStatCaliberWeights(periodType, periods, projectID)

	pending := make([]string, 0, len(periods))
	background := make([]string, 0, 1)
	s.kpiMu.Lock()
	if s.kpiSettledAt == nil {
		s.kpiSettledAt = map[string]time.Time{}
		s.kpiSettling = map[string]bool{}
	}
	for _, period := range periods {
		key := periodType + "|" + period + "|" + uintToString(projectID)
		w, exists := settledCalibers[period]
		fresh := exists && w == expectedCaliber
		if period == cur {
			// 当前周期数据仍在变化：1 分钟内复用上次结果
			if last, ok := s.kpiSettledAt[key]; ok && now.Sub(last) < time.Minute {
				continue
			}
		} else if fresh {
			// 历史周期已结算且权重未变，直接读取
			continue
		}
		if s.kpiSettling[key] {
			continue
		}
		s.kpiSettling[key] = true
		if fresh {
			// 已有结果，后台刷新，页面立即返回旧值
			background = append(background, period)
		} else {
			pending = append(pending, period)
		}
	}
	s.kpiMu.Unlock()

	if len(background) > 0 {
		go func() {
			_ = s.settleKPIPeriods(periodType, background, []uint64{projectID})
			s.markSettled(periodType, background, projectID)
		}()
	}
	if len(pending) == 0 {
		return
	}
	_ = s.settleKPIPeriods(periodType, pending, []uint64{projectID})
	s.markSettled(periodType, pending, projectID)
}

func (s *AnalyticsService) markSettled(periodType string, periods []string, projectID uint64) {
	s.kpiMu.Lock()
	for _, period := range periods {
		key := periodType + "|" + period + "|" + uintToString(projectID)
		delete(s.kpiSettling, key)
		s.kpiSettledAt[key] = time.Now()
	}
	s.kpiMu.Unlock()
}

// settleKPI 结算单个周期的 KPI。
func (s *AnalyticsService) settleKPI(periodType, period string, projects []uint64) error {
	return s.settleKPIPeriods(periodType, []string{period}, projects)
}

// settleKPIPeriods 批量结算多个周期：数据源、权重与人员只加载一次，各周期在内存中分桶计算。
func (s *AnalyticsService) settleKPIPeriods(periodType string, periods []string, projects []uint64) error {
	type periodItem struct {
		period, start, end string
	}
	today := dateutil.Today()
	items := make([]periodItem, 0, len(periods))
	minStart, maxEnd := "", ""
	for _, period := range periods {
		start, end, err := periodRange(periodType, period)
		if err != nil {
			continue
		}
		if end > today {
			end = today
		}
		if end < start {
			continue
		}
		items = append(items, periodItem{period: period, start: start, end: end})
		if minStart == "" || start < minStart {
			minStart = start
		}
		if end > maxEnd {
			maxEnd = end
		}
	}
	if len(items) == 0 {
		return nil
	}

	weights := s.currentWeights()
	uids := []uint64{}
	for _, u := range s.repo.AllUsers() {
		if u.Role == "duty" || u.Role == "supervisor" {
			uids = append(uids, u.ID)
		}
	}
	// 整个区间一次加载，后续按周期/人员/项目在内存中计算，避免逐周期重复查库
	src := s.Q.PrepareReportSource(minStart, maxEnd, 0, true)

	periodList := make([]string, 0, len(items))
	for _, it := range items {
		periodList = append(periodList, it.period)
	}
	// 已有结算记录一次读出
	existing := s.repo.KPIStatsForPeriods(periodType, periodList, projects)
	existMap := make(map[string]entity.KPIPeriodStat, len(existing))
	for _, st := range existing {
		existMap[st.Period+"|"+uintToString(st.ProjectID)+"|"+uintToString(st.UserID)] = st
	}

	// 贡献事件一次读出，按周期、项目、人员分桶；全项目维度单独汇总，项目维度只计本项目。
	type contributionKey struct {
		period    string
		projectID uint64
		userID    uint64
	}
	type contributionCounts struct {
		knowledge, task, incident, improvement int
	}
	contributions := map[contributionKey]*contributionCounts{}
	bump := func(period string, projectID, userID uint64, kind string) {
		if period == "" {
			return
		}
		key := contributionKey{period: period, projectID: projectID, userID: userID}
		c, ok := contributions[key]
		if !ok {
			c = &contributionCounts{}
			contributions[key] = c
		}
		switch kind {
		case "knowledge":
			c.knowledge++
		case "task":
			c.task++
		case "incident":
			c.incident++
		case "improvement":
			c.improvement++
		}
	}
	bumpRecord := func(period string, projectID, userID uint64, kind string) {
		bump(period, 0, userID, kind)
		if projectID > 0 {
			bump(period, projectID, userID, kind)
		}
	}
	for _, rec := range s.repo.KnowledgeContributionRecords(uids, minStart, maxEnd) {
		bumpRecord(periodOfDate(periodType, rec.CreatedAt.Format(dateutil.DateLayout)), rec.ProjectID, rec.UserID, "knowledge")
	}
	for _, rec := range s.repo.TaskContributionRecords(uids, minStart, maxEnd) {
		bumpRecord(periodOfDate(periodType, rec.CreatedAt.Format(dateutil.DateLayout)), rec.ProjectID, rec.UserID, "task")
	}
	for _, rec := range s.repo.IncidentContributionRecords(uids, minStart, maxEnd) {
		bumpRecord(periodOfDate(periodType, rec.CreatedAt.Format(dateutil.DateLayout)), rec.ProjectID, rec.UserID, "incident")
	}
	for _, rec := range s.repo.ImprovementBonusRecords(uids, minStart, maxEnd) {
		bumpRecord(periodOfDate(periodType, rec.ReviewedDate), rec.ProjectID, rec.UserID, "improvement")
	}

	var creates []entity.KPIPeriodStat
	var updates []repository.KPIStatUpdate
	now := time.Now()
	for _, it := range items {
		for _, pid := range projects {
			sub := src
			if pid > 0 {
				sub = src.FilterProject(pid)
			}
			for _, uid := range uids {
				m := sub.Compute("staff", uid, 0, it.start, it.end)
				contrib := contributions[contributionKey{period: it.period, projectID: pid, userID: uid}]
				var knowledgeCount, taskCount, incidentCount, improvementCount int
				if contrib != nil {
					knowledgeCount, taskCount = contrib.knowledge, contrib.task
					incidentCount, improvementCount = contrib.incident, contrib.improvement
				}
				knowledgeBonus := contributionPoints(knowledgeCount, 2)
				taskBonus := contributionPoints(taskCount, 1)
				incidentBonus := contributionPoints(incidentCount, 1)
				improvementBonus := contributionPoints(improvementCount, 2)
				contributionBonus := knowledgeBonus + taskBonus + incidentBonus + improvementBonus
				bonusWeight := weights["bonus_weight"]
				// bonus_weight 以百分比系数存储（100 = 1.00 倍），实际乘数需除以 100。
				weightedBonus := round2(contributionBonus * float64(bonusWeight) / 100)
				raw := map[string]float64{"task_due": float64(m.TaskDue), "task_done": round2(m.TaskDone), "missed": float64(m.Missed),
					"inc_total": float64(m.IncTotal), "resp_n": float64(m.RespN), "resp_ok": round2(m.RespOK),
					"expected": float64(m.Expected), "actual": float64(m.Actual), "imp_total": float64(m.ImpTotal), "imp_done": float64(m.ImpDone),
					"knowledge_count": float64(knowledgeCount), "task_reg_count": float64(taskCount),
					"incident_reg_count": float64(incidentCount), "improvement_adopted_count": float64(improvementCount),
					"knowledge_bonus": knowledgeBonus, "task_reg_bonus": taskBonus,
					"incident_reg_bonus": incidentBonus, "improvement_bonus": improvementBonus,
					"bonus_raw": contributionBonus, "bonus_weight": float64(bonusWeight)}
				scores := map[string]float64{}
				taskRate := pctF(m.TaskDone, m.TaskDue)
				missScore := 100 - float64(m.Missed)*10
				if missScore < 0 {
					missScore = 0
				}
				respRate := pctF(m.RespOK, m.RespN)
				impRate := pct(m.ImpDone, m.ImpTotal)
				attRate := pct(m.Actual, m.Expected)
				scores["task_rate"] = taskRate
				scores["miss_rate"] = missScore
				scores["response_rate"] = respRate
				scores["improvement_rate"] = impRate
				scores["attendance_rate"] = attRate
				total := 0.0
				wsum := 0
				pairs := [][2]float64{
					{taskRate, float64(weights["task_rate"])},
					{missScore, float64(weights["miss_rate"])},
					{respRate, float64(weights["response_rate"])},
					{impRate, float64(weights["improvement_rate"])},
					{attRate, float64(weights["attendance_rate"])},
				}
				for _, pr := range pairs {
					total += pr[0] * pr[1]
					wsum += int(pr[1])
				}
				if wsum > 0 {
					total = total / float64(wsum)
				}
				bonus := weightedBonus
				final := total + bonus
				rawJSON, _ := json.Marshal(raw)
				scoreJSON, _ := json.Marshal(scores)
				weightJSON, _ := json.Marshal(weights)
				fp := fingerprint([]interface{}{kpiCaliberVersion, raw, scores, weights, bonus})
				key := it.period + "|" + uintToString(pid) + "|" + uintToString(uid)
				old, ok := existMap[key]
				if !ok {
					creates = append(creates, entity.KPIPeriodStat{PeriodType: periodType, Period: it.period, ProjectID: pid, UserID: uid,
						RawJSON: string(rawJSON), ScoreJSON: string(scoreJSON), WeightJSON: string(weightJSON),
						TotalScore: round1(final), Bonus: bonus, Fingerprint: fp, CaliberVersion: kpiCaliberVersion, ComputedAt: now})
					continue
				}
				if old.Fingerprint == fp {
					continue
				}
				updates = append(updates, repository.KPIStatUpdate{ID: old.ID, RawJSON: string(rawJSON), ScoreJSON: string(scoreJSON),
					WeightJSON: string(weightJSON), TotalScore: round1(final), Bonus: bonus, Fingerprint: fp,
					CaliberVersion: kpiCaliberVersion, RecalcCount: old.RecalcCount + 1})
			}
		}
	}
	if err := s.repo.BatchUpdateKPIStats(updates, now); err != nil {
		return err
	}
	return s.repo.BatchInsertKPIStats(creates)
}

// contributionPoints 单类贡献按件计分，每类每周期最多 10 分；四类贡献合并展示为总加分。
func contributionPoints(count, points int) float64 {
	score := float64(count * points)
	if score > 10 {
		return 10
	}
	return score
}

func pct(n, d int) float64 {
	if d <= 0 {
		return 0
	}
	return round1(float64(n) / float64(d) * 100)
}

// kpiCaliberVersion KPI 考核口径版本；v6 = 贡献加分系数按百分比存储（100 = 1.00 倍，乘数 = 系数 ÷ 100），
// 其余同 v5（权重为相对系数，合计可超 100），贡献加分按独立权重计入综合得分。
const kpiCaliberVersion = "v6"

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// pctF 分母为整型应然量、分子为加权完成量（可超 100%）。
func pctF(n float64, d int) float64 {
	if d <= 0 {
		return 0
	}
	return round1(n / float64(d) * 100)
}

// KPIDetail 返回单个人员的 KPI 明细与近 6 个周期趋势。
func (s *AnalyticsService) KPIDetail(periodType, period string, userID uint64) (*KPIUserDetail, error) {
	res, err := s.KPI(periodType, period, 0)
	if err != nil {
		return nil, err
	}
	det := &KPIUserDetail{Trend: []KPIUnitTrend{}}
	for _, row := range res.Rows {
		if row.User.ID == userID {
			det.Current = row
			det.User = row.User
			break
		}
	}
	// 近 6 个周期趋势
	periods := previousPeriods(periodType, period, 6)
	s.refreshKPIScopes(periodType, periods, 0)
	det.Trend = s.Q.KPIUserTrend(periodType, periods, userID)
	return det, nil
}

func currentPeriod(periodType string) string {
	today := dateutil.Today()
	switch periodType {
	case "quarter":
		y, m, _ := dateutil.Parse(today).Date()
		return fmt.Sprintf("%d-Q%d", y, (int(m)-1)/3+1)
	case "year":
		return today[:4]
	default:
		return today[:7]
	}
}

// KPITrend 结算并返回近 N 个周期的 KPI 走势；user_id 为空时取团队平均。
func (s *AnalyticsService) KPITrend(periodType string, projectID, userID uint64, periods int) ([]KPITrendPoint, error) {
	if periodType == "" {
		periodType = "month"
	}
	if periods <= 0 || periods > 24 {
		periods = 6
	}
	periodsList := previousPeriods(periodType, currentPeriod(periodType), periods)
	s.refreshKPIScopes(periodType, periodsList, projectID)
	return s.Q.KPITrendPoints(periodType, periodsList, projectID, userID), nil
}

// RecalcRange 手动重算指定区间的日报与 KPI，写审计。
func (s *AnalyticsService) RecalcRange(p principal.Principal, from, to string) (int, error) {
	if from == "" || to == "" {
		return 0, apperr.BadRequest("重算区间不能为空")
	}
	if to < from {
		return 0, apperr.BadRequest("结束日期不得早于开始日期")
	}
	if err := s.SettleRange(from, to); err != nil {
		return 0, err
	}
	days := len(dateutil.DaysBetween(from, to))
	cur := dateutil.MonthStart(from)
	for cur <= to {
		_ = s.SettleKPIPeriod("month", cur[:7])
		next := dateutil.Parse(dateutil.MonthEnd(cur)).AddDate(0, 0, 1)
		cur = next.Format(dateutil.DateLayout)
	}
	s.audit(p, "stat.recalc", "report_daily_stat", from+"~"+to, map[string]interface{}{"from": from, "to": to})
	return days, nil
}

func previousPeriods(periodType, period string, n int) []string {
	var out []string
	switch periodType {
	case "month":
		start := period + "-01"
		for i := n - 1; i >= 0; i-- {
			t := dateutil.Parse(start).AddDate(0, -i, 0)
			out = append(out, t.Format("2006-01"))
		}
	case "quarter":
		if len(period) != 7 {
			return out
		}
		year := period[:4]
		q := int(period[6] - '0')
		base := dateutil.Parse(fmt.Sprintf("%s-%02d-01", year, (q-1)*3+1))
		for i := n - 1; i >= 0; i-- {
			t := base.AddDate(0, -i*3, 0)
			out = append(out, fmt.Sprintf("%d-Q%d", t.Year(), (int(t.Month())-1)/3+1))
		}
	case "year":
		base := dateutil.Parse(period + "-01-01")
		for i := n - 1; i >= 0; i-- {
			out = append(out, fmt.Sprintf("%d", base.AddDate(-i, 0, 0).Year()))
		}
	}
	return out
}
