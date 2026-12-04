package dto

import (
	"time"

	"ops-server/internal/domain/entity"
	"ops-server/internal/domain/enum"
)

// ---------- 值班台 ----------

type DashMetrics struct {
	OnDuty           int  `json:"on_duty"`
	MyTasks          int  `json:"my_tasks"`
	OpenIncidents    int  `json:"open_incidents"`
	PendingApprovals int  `json:"pending_approvals"`
	HasP1            bool `json:"has_p1"`
}

type DashPerson struct {
	User    UserBrief  `json:"user"`
	Planned *UserBrief `json:"planned,omitempty"`
	ShiftID uint64     `json:"shift_id,string"`
}

type DashShift struct {
	Shift  entity.Shift `json:"shift"`
	People []DashPerson `json:"people"`
}

type DashboardResult struct {
	Date          string           `json:"date"`
	Metrics       DashMetrics      `json:"metrics"`
	Shifts        []DashShift      `json:"shifts"`
	Projects      []ProjectRow     `json:"projects"`
	Reminders     []IncidentGroup  `json:"reminders"`
	PendingLeaves []LeaveRow       `json:"pending_leaves"`
	PendingImps   []ImprovementRow `json:"pending_improvements"`
	RecentLeaves  []LeaveRow       `json:"recent_leaves"`
	OpenIncidents []IncidentRow    `json:"open_incidents"`
	MyTasks       []TaskRow        `json:"my_tasks"`
	CanApprove    bool             `json:"can_approve"`
}

type OverviewMetrics struct {
	MyTasks          int `json:"my_tasks"`
	TodoTasks        int `json:"todo_tasks"`
	OpenIncidents    int `json:"open_incidents"`
	PendingApprovals int `json:"pending_approvals"`
}

// ---------- 归因分析 ----------

type CategoryStat struct {
	Category     string  `json:"category"`
	CategoryName string  `json:"category_name"`
	Count        int     `json:"count"`
	Percent      float64 `json:"percent"`
}

type IncidentGroup struct {
	Key            string        `json:"key"`
	ProjectID      uint64        `json:"project_id,string,omitempty"`
	ProjectName    string        `json:"project_name,omitempty"`
	Category       string        `json:"category"`
	CategoryName   string        `json:"category_name"`
	Count30        int           `json:"count_30d"`
	Total          int           `json:"total"`
	FirstAt        time.Time     `json:"first_at"`
	LastAt         time.Time     `json:"last_at"`
	AvgGapDays     float64       `json:"avg_gap_days"`
	OpenCount      int           `json:"open_count"`
	LatestAttr     string        `json:"latest_attr"`
	LatestAttrName string        `json:"latest_attr_name"`
	RecentTitle    string        `json:"recent_title"`
	RecentCode     string        `json:"recent_code"`
	OpsResponsible bool          `json:"ops_responsible"`
	Recurring      bool          `json:"recurring"`
	Incidents      []IncidentRow `json:"incidents,omitempty"`
}

type AttributionStat struct {
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
	Ops     bool    `json:"ops"`
}

type AttributionResult struct {
	Days             int               `json:"days"`
	Total            int               `json:"total"`
	OpenCount        int               `json:"open_count"`
	OpsCount         int               `json:"ops_count"`
	OpsRate          float64           `json:"ops_rate"`
	AvgResponse      float64           `json:"avg_response"`
	AvgClose         float64           `json:"avg_close"`
	RecurringGroups  int               `json:"recurring_groups"`
	RepeatGroups     int               `json:"repeat_groups"`
	AttributionStats []AttributionStat `json:"attribution_stats"`
	Distribution     []CategoryStat    `json:"distribution"`
	Groups           []IncidentGroup   `json:"groups"`
	LevelCounts      map[string]int    `json:"level_counts"`
}

// ---------- 报表 ----------

// CheckinShift 当前用户某日的在班班次与签到状态。
type CheckinShift struct {
	ShiftID   uint64 `json:"shift_id,string"`
	Name      string `json:"name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Status    string `json:"status"`
	Checked   bool   `json:"checked"`
}

type ReportRow struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	TaskDue     int      `json:"task_due"`
	TaskDone    float64  `json:"task_done"`
	TaskRate    *float64 `json:"task_rate"`
	Missed      int      `json:"missed"`
	IncTotal    int      `json:"inc_total"`
	IncP1       int      `json:"inc_p1"`
	IncP2       int      `json:"inc_p2"`
	IncP3       int      `json:"inc_p3"`
	IncP4       int      `json:"inc_p4"`
	AvgResponse *float64 `json:"avg_response"`
	AvgClose    *float64 `json:"avg_close"`
	RespRate    *float64 `json:"resp_rate"`
	Expected    int      `json:"expected_duty"`
	Actual      int      `json:"actual_duty"`
	DutyRate    *float64 `json:"duty_rate"`
	LeaveDays   int      `json:"leave_days"`
	BackupDays  int      `json:"backup_days"`
	VacancyDays int      `json:"vacancy_days"`
	ImpTotal    int      `json:"imp_total"`
	ImpDone     int      `json:"imp_done"`
	ImpRate     *float64 `json:"imp_rate"`
	OpsInc      int      `json:"ops_inc"`
}

type ReportResult struct {
	Dim     string      `json:"dim"`
	From    string      `json:"from"`
	To      string      `json:"to"`
	Rows    []ReportRow `json:"rows"`
	Summary ReportRow   `json:"summary"`
}

type TrendPoint struct {
	Date     string   `json:"date"`
	TaskRate *float64 `json:"task_rate"`
	DutyRate *float64 `json:"duty_rate"`
	RespRate *float64 `json:"resp_rate"`
	ImpRate  *float64 `json:"imp_rate"`
	IncTotal int      `json:"inc_total"`
	Missed   int      `json:"missed"`
	OnDuty   int      `json:"on_duty"`
}

// ---------- KPI ----------

type KPIRow struct {
	Rank       int                `json:"rank"`
	User       UserBrief          `json:"user"`
	ProjectID  uint64             `json:"project_id,string"`
	Raw        map[string]float64 `json:"raw"`
	Scores     map[string]float64 `json:"scores"`
	Weights    map[string]int     `json:"weights"`
	TotalScore float64            `json:"total_score"`
	Bonus      float64            `json:"bonus"`
}

type KPIResult struct {
	PeriodType  string         `json:"period_type"`
	Period      string         `json:"period"`
	PeriodStart string         `json:"period_start"`
	PeriodEnd   string         `json:"period_end"`
	Weights     map[string]int `json:"weights"`
	Rows        []KPIRow       `json:"rows"`
}

type KPIUserDetail struct {
	User    UserBrief      `json:"user"`
	Current KPIRow         `json:"current"`
	Trend   []KPIUnitTrend `json:"trend"`
}

type KPIUnitTrend struct {
	Period string  `json:"period"`
	Score  float64 `json:"score"`
}

type KPITrendPoint struct {
	Period     string  `json:"period"`
	TotalScore float64 `json:"total_score"`
	Bonus      float64 `json:"bonus"`
}

// ---------- 统计运维 ----------

// JobRunRow / StatDirtyRangeRow 沿用实体结构，统一由 dto 暴露页面模型。
type JobRunRow = entity.JobRun

// JobPlan 描述后台任务的调度计划，供页面展示与漏跑判断。
type JobPlan struct {
	JobType       string
	Schedule      string
	Hour          int
	Minute        int
	GraceMin      int
	BizDateOffset int
	IntervalMin   int
}

// JobPlans 顺序即页面展示顺序，与 scheduler 中的 cron 配置保持一致。
var JobPlans = []JobPlan{
	{JobType: enum.JobDutyMaterialize, Schedule: "每日 00:05", Hour: 0, Minute: 5, GraceMin: 10},
	{JobType: enum.JobDutyRefresh, Schedule: "每 5 分钟", GraceMin: 3, IntervalMin: 5},
	{JobType: enum.JobTaskGenerate, Schedule: "每日 01:10", Hour: 1, Minute: 10, GraceMin: 10},
	{JobType: enum.JobReportSettle, Schedule: "每日 03:00（结算昨日）", Hour: 3, Minute: 0, GraceMin: 15, BizDateOffset: -1},
	{JobType: enum.JobKPISettle, Schedule: "每日 05:00（随补跑）", Hour: 5, Minute: 0, GraceMin: 90},
	{JobType: enum.JobReconcile, Schedule: "每日 03:00（近 120 天）", Hour: 3, Minute: 0, GraceMin: 45, BizDateOffset: -1},
}

// DueSlot 返回最近一个已到的计划时刻与下一次计划时刻。
func (p JobPlan) DueSlot(now time.Time) (time.Time, time.Time) {
	if p.IntervalMin > 0 {
		step := int64(p.IntervalMin * 60)
		last := time.Unix(now.Unix()/step*step, 0).In(now.Location())
		return last, last.Add(time.Duration(step) * time.Second)
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), p.Hour, p.Minute, 0, 0, now.Location())
	if now.Before(today) {
		return today.AddDate(0, 0, -1), today
	}
	return today, today.AddDate(0, 0, 1)
}

// Expected 返回最近一班应对应的业务日期。
func (p JobPlan) Expected(now time.Time) string {
	due, _ := p.DueSlot(now)
	return due.AddDate(0, 0, p.BizDateOffset).Format("2006-01-02")
}

// NextRunText 返回下一次计划执行的展示文本。
func (p JobPlan) NextRunText(now time.Time) string {
	_, next := p.DueSlot(now)
	if next.Year() == now.Year() && next.YearDay() == now.YearDay() {
		return "今天 " + next.Format("15:04")
	}
	return "明天 " + next.Format("15:04")
}

// Missed 判断最近一班是否漏跑：已过宽限期，且对应业务日期没有成功记录。
func (p JobPlan) Missed(now time.Time, hasSuccess bool) bool {
	due, _ := p.DueSlot(now)
	if now.Before(due.Add(time.Duration(p.GraceMin) * time.Minute)) {
		return false
	}
	return !hasSuccess
}

// MissedLatest 用于高频任务：最近一班之后没有成功执行即视为漏跑。
func (p JobPlan) MissedLatest(now time.Time, lastSuccess *time.Time) bool {
	due, _ := p.DueSlot(now)
	if now.Before(due.Add(time.Duration(p.GraceMin) * time.Minute)) {
		return false
	}
	return lastSuccess == nil || lastSuccess.Before(due)
}

// JobOverviewRow 是任务最新执行状态与调度计划的合并视图。
type JobOverviewRow struct {
	JobRunRow
	Schedule string `json:"schedule"`
	NextRun  string `json:"next_run"`
	Missed   bool   `json:"missed"`
	// ExpectedBizDate 最近一班应对应的业务日期（T+1 任务为昨天）。
	// 漏跑补跑应以该日期为准，而不是最新执行记录里的日期。
	ExpectedBizDate string `json:"expected_biz_date,omitempty"`
	// BizDateOffset 计划日期 → 业务日期的偏移天数（T+1 任务为 -1，其余为 0）。
	// 前端按「计划日期」选择补跑班次时，用它换算成业务日期。
	BizDateOffset int `json:"biz_date_offset,omitempty"`
}

type StatDirtyRangeRow = entity.StatDirtyRange

// JobRunAttemptRow 沿用实体结构，展示单次执行明细。
type JobRunAttemptRow = entity.JobRunAttempt

type StatMetaResult struct {
	CaliberVersion string `json:"caliber_version"`
	SettledDays    int64  `json:"settled_days"`
	LastSettled    string `json:"last_settled"`
	PendingRanges  int64  `json:"pending_ranges"`
	FailedTotal    int64  `json:"failed_total"`
}
