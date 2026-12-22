package dto

import (
	"time"

	"ops-server/internal/domain/entity"
)

// TaskProgress 是任务检查项完成进度。
type TaskProgress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// TaskRow 是任务列表/详情的读模型。
type TaskRow struct {
	ID               uint64       `json:"id,string"`
	TaskNo           string       `json:"task_no"`
	Title            string       `json:"title"`
	Kind             string       `json:"kind"`
	Category         string       `json:"category"`
	ProjectID        uint64       `json:"project_id,string,omitempty"`
	ProjectName      string       `json:"project_name,omitempty"`
	EnvCode          string       `json:"env_code"`
	ShiftID          uint64       `json:"shift_id,string,omitempty"`
	ShiftName        string       `json:"shift_name,omitempty"`
	TaskDate         string       `json:"task_date"`
	TaskTime         string       `json:"task_time"`
	Assignee         UserBrief    `json:"assignee"`
	OriginAssignee   UserBrief    `json:"origin_assignee"`
	Executors        []UserBrief  `json:"executors"`
	Status           string       `json:"status"`
	PlanTemplateID   *uint64      `json:"plan_template_id,string,omitempty"`
	Progress         TaskProgress `json:"progress"`
	Abnormal         int          `json:"abnormal"`
	Overdue          bool         `json:"overdue"`
	Description      string       `json:"description"`
	OperationProcess string       `json:"operation_process"`
	ExecutionResult  string       `json:"execution_result"`
	ReassignedFrom   *uint64      `json:"reassigned_from,string,omitempty"`
	CancelReason     string       `json:"cancel_reason,omitempty"`
	CancelledAt      *time.Time   `json:"cancelled_at"`
	CompletedAt      *time.Time   `json:"completed_at"`
	CompletedByName  string       `json:"completed_by_name,omitempty"`
	CancelledByName  string       `json:"cancelled_by_name,omitempty"`
	Version          int          `json:"version"`
	CreatedAt        time.Time    `json:"created_at"`
}

// TaskItemRow 是任务检查项读模型。
type TaskItemRow struct {
	ID         uint64     `json:"id,string"`
	Title      string     `json:"title"`
	Required   bool       `json:"required"`
	Done       bool       `json:"done"`
	Abnormal   bool       `json:"abnormal"`
	Result     string     `json:"result"`
	IncidentID *uint64    `json:"incident_id,string,omitempty"`
	SortNo     int        `json:"sort_no"`
	DoneAt     *time.Time `json:"done_at"`
	Version    int        `json:"version"`
}

// TaskDetail 是任务详情整页响应。
type TaskDetail struct {
	Task      TaskRow               `json:"task"`
	Items     []TaskItemRow         `json:"items"`
	Template  string                `json:"template,omitempty"`
	Handovers []entity.TaskHandover `json:"handovers"`
}

// TaskQuery 是任务列表的筛选条件。
type TaskQuery struct {
	Status    string
	Category  string
	ProjectID uint64
	Assignee  uint64
	Date      string
	DateFrom  string
	DateTo    string
	Keyword   string
	Mine      bool
	Page      int
	Size      int
	// All 为 true 时按业务条件取回全部记录，不做分页截断。
	All bool
}

// ItemInput 是检查项填写入参。
type ItemInput struct {
	ItemID   string `json:"item_id"`
	Abnormal bool   `json:"abnormal"`
	Result   string `json:"result"`
	Version  int    `json:"version"`
}

// OperationResultInput 是操作类任务的整段执行结果入参。
type OperationResultInput struct {
	Result string `json:"result"`
}

// PlanTaskInput 是计划任务新建入参。
type PlanTaskInput struct {
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Category         string   `json:"category"`
	OperationProcess string   `json:"operation_process"`
	ProjectID        string   `json:"project_id"`
	EnvCode          string   `json:"env_code"`
	ShiftID          string   `json:"shift_id"`
	TaskDate         string   `json:"task_date"`
	TaskTime         string   `json:"task_time"`
	AssigneeID       string   `json:"assignee_id"`
	Items            []string `json:"items"`
}

// PlanTemplateInput 是周期性计划任务模板的保存入参（新建与编辑共用）。
type PlanTemplateInput struct {
	ID               uint64   `json:"id"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Category         string   `json:"category"`
	OperationProcess string   `json:"operation_process"`
	ProjectID        string   `json:"project_id"`
	EnvCode          string   `json:"env_code"`
	Freq             string   `json:"freq"`   // day / week / month
	IntervalVal      int      `json:"interval_val"` // 每 N 周 / 每 N 月
	Weekdays         []uint64 `json:"weekdays"`     // 1-7 = 周一~周日
	MonthDays        []uint64 `json:"month_days"`   // 1-31
	TaskTime         string   `json:"task_time"`
	OwnerMode        string   `json:"owner_mode"` // fixed / onduty
	OwnerIDs         []string `json:"owner_ids"`
	StartDate        string   `json:"start_date"`
	EndDate          string   `json:"end_date"`
	Items            []string `json:"items"`
	SkipWeekend      bool     `json:"skip_weekend"`
	SkipHoliday      bool     `json:"skip_holiday"`
	Active           *bool    `json:"active"`
	Version          int      `json:"version"`
}
