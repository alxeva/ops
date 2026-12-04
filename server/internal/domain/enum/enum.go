package enum

const (
	RoleAdmin      = "admin"
	RoleSupervisor = "supervisor"
	RoleDuty       = "duty"
)

func IsManager(role string) bool { return role == RoleAdmin || role == RoleSupervisor }
func IsAdmin(role string) bool   { return role == RoleAdmin }

// 任务
const (
	TaskTodo      = "todo"
	TaskDoing     = "doing"
	TaskDone      = "done"
	TaskCancelled = "cancelled"

	TaskKindCycle = "cycle"
	TaskKindPlan  = "plan"
)

// 故障
const (
	IncidentOpen       = "open"
	IncidentProcessing = "processing"
	IncidentResolved   = "resolved"
	IncidentClosed     = "closed"

	IncidentSourceManual  = "manual"
	IncidentSourceTask    = "task"
	IncidentSourceWebhook = "webhook"
)

// 请假
const (
	LeavePending  = "pending"
	LeaveApproved = "approved"
	LeaveRejected = "rejected"
	LeaveRevoked  = "revoked"
)

// 改进
const (
	ImpPending    = "pending"
	ImpRejected   = "rejected"
	ImpEvaluating = "evaluating"
	ImpOngoing    = "ongoing"
	ImpVerified   = "verified"
	ImpClosed     = "closed"
)

// 项目
const (
	ProjectPlanning = "planning"
	ProjectActive   = "active"
	ProjectPaused   = "paused"
	ProjectDone     = "done"
)

// 知识
const (
	KBTypeProject    = "project"
	KBTypeIncident   = "incident"
	KBTypeInspection = "inspection"

	KBDraft     = "draft"
	KBPublished = "published"
)

// 模板频次
const (
	FreqShift = "shift"
	FreqDay   = "day"
	FreqWeek  = "week"
	FreqMonth = "month"
)

// 当班记录
const (
	EntryNormal   = "normal"
	EntryUnfilled = "unfilled"

	SourcePlan          = "plan"
	SourceLeaveBackup   = "leave_backup"
	SourceLeaveUnfilled = "leave_unfilled"
	SourceManual        = "manual"
)

// 调班
const (
	AdjustSwap   = "swap"
	AdjustRemove = "remove"
	AdjustAdd    = "add"
)

// 人员
const (
	UserActive   = "active"
	UserDisabled = "disabled"
)

// 后台任务
const (
	JobDutyMaterialize = "duty_materialize"
	JobDutyRefresh     = "duty_refresh"
	JobTaskGenerate    = "task_generate"
	JobReportSettle    = "report_settle"
	JobKPISettle       = "kpi_settle"
	JobReconcile       = "stat_reconcile"
)

// 统计维度
const (
	DimAll     = "all"
	DimProject = "project"
	DimStaff   = "staff"
)

const CaliberVersion = "v1"

var LevelOrder = []string{"P1", "P2", "P3", "P4"}

// LevelFromSeverity 告警等级映射。
func LevelFromSeverity(severity string) string {
	switch severity {
	case "critical":
		return "P1"
	case "warning":
		return "P2"
	case "info":
		return "P3"
	default:
		return "P3"
	}
}

// InferCategory 根据标题/描述关键词推断故障归类。
func InferCategory(text string) string {
	rules := []struct {
		code string
		keys []string
	}{
		{"cache", []string{"缓存", "cache", "redis", "memcache"}},
		{"database", []string{"数据库", "mysql", "db", "慢查询", "连接池", "主从"}},
		{"network", []string{"网络", "丢包", "延迟", "dns", "带宽", "network"}},
		{"host", []string{"主机", "内存", "cpu", "磁盘", "负载", "host"}},
		{"idc", []string{"机房", "断电", "空调", "idc"}},
		{"capacity", []string{"容量", "扩容", "配额", "capacity"}},
		{"security", []string{"安全", "攻击", "漏洞", "越权", "security"}},
		{"app", []string{"应用", "服务", "接口", "超时", "5xx", "app"}},
	}
	for _, r := range rules {
		for _, k := range r.keys {
			if containsFold(text, k) {
				return r.code
			}
		}
	}
	return "other"
}

func containsFold(s, sub string) bool {
	if len(sub) == 0 || len(s) < len(sub) {
		return false
	}
	ls := []rune(lower(s))
	lsub := []rune(lower(sub))
	for i := 0; i+len(lsub) <= len(ls); i++ {
		ok := true
		for j := range lsub {
			if ls[i+j] != lsub[j] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}
