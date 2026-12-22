package entity

import "time"

type InspectionTemplate struct {
	ID        uint64  `json:"id,string"`
	Name      string  `json:"name"`
	Freq      string  `json:"freq"`
	ShiftIDs  IDList  `db:"shift_ids" json:"shift_ids"` // 适用班次；空 = 全部班次
	OwnerIDs  IDList  `db:"owner_ids" json:"owner_ids"` // 指定责任人；空 = 当班人共担
	ProjectID *uint64 `json:"project_id,string"`
	EnvCode   string  `json:"env_code"`
	Active    bool    `json:"active"`
	Timestamps
	CreatedBy uint64     `json:"created_by,string"`
	UpdatedBy uint64     `json:"updated_by,string"`
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"-"`
}

type TemplateItem struct {
	ID         uint64 `json:"id,string"`
	TemplateID uint64 `json:"template_id,string"`
	SortNo     int    `json:"sort_no"`
	Title      string `json:"title"`
	Required   bool   `json:"required"`
	Timestamps
}

type Task struct {
	ID               uint64     `json:"id,string"`
	TaskNo           string     `json:"task_no"`
	Kind             string     `json:"kind"`
	Category         string     `json:"category"` // inspection=巡检类，operation=操作类
	Title            string     `json:"title"`
	TemplateID       *uint64    `json:"template_id,string"`
	PlanTemplateID   *uint64    `db:"plan_template_id" json:"plan_template_id,string"` // 生成来源的周期计划模板
	ProjectID        *uint64    `json:"project_id,string"`
	EnvCode          string     `json:"env_code"`
	ShiftID          *uint64    `json:"shift_id,string"`
	TaskDate         string     `json:"task_date"`
	TaskTime         string     `json:"task_time"`
	AssigneeID       uint64     `json:"assignee_id,string"`
	OriginAssigneeID uint64     `json:"origin_assignee_id,string"`
	ExecutorIDs      IDList     `db:"executor_ids" json:"executor_ids"`
	Status           string     `json:"status"`
	Description      string     `json:"description"`
	OperationProcess string     `json:"operation_process"`
	ExecutionResult  string     `json:"execution_result"`
	Note             string     `json:"note"`
	CompletedAt      *time.Time `json:"completed_at"`
	CompletedBy      *uint64    `db:"completed_by" json:"completed_by,string"` // 填写执行结果并关单的人
	CancelledAt      *time.Time `json:"cancelled_at"`
	CancelledBy      *uint64    `json:"cancelled_by,string"`
	CancelReason     string     `json:"cancel_reason"`
	ReassignedFrom   *uint64    `json:"reassigned_from,string"`
	ItemTotal        int        `json:"item_total"`
	ItemDone         int        `json:"item_done"`
	RequiredTotal    int        `json:"required_total"`
	RequiredDone     int        `json:"required_done"`
	AbnormalTotal    int        `json:"abnormal_total"`
	DedupeKey        *string    `json:"dedupe_key"`
	Timestamps
	CreatedBy uint64 `json:"created_by,string"`
	UpdatedBy uint64 `json:"updated_by,string"`
	Version   int    `json:"version"`
}

type TaskItem struct {
	ID           uint64     `json:"id,string"`
	TaskID       uint64     `json:"task_id,string"`
	SourceItemID *uint64    `json:"source_item_id,string"`
	SortNo       int        `json:"sort_no"`
	Title        string     `json:"title"`
	Required     bool       `json:"required"`
	Done         bool       `json:"done"`
	Abnormal     bool       `json:"abnormal"`
	Result       string     `json:"result"`
	IncidentID   *uint64    `json:"incident_id,string"`
	DoneAt       *time.Time `json:"done_at"`
	Timestamps
	Version int `json:"version"`
}

// PlanTaskTemplate 周期性计划任务模板：按频率规则由每日定时任务自动生成任务实例。
type PlanTaskTemplate struct {
	ID               uint64   `json:"id,string"`
	Title            string   `json:"title"`
	Category         string   `json:"category"` // inspection=巡检类，operation=操作类
	Description      string   `json:"description"`
	OperationProcess string   `json:"operation_process"`
	Freq             string   `json:"freq"` // day=每天，week=每周，month=每月
	IntervalVal      int      `db:"interval_val" json:"interval_val"` // 每 N 周 / 每 N 月，默认 1
	Weekdays         IDList   `db:"weekdays" json:"weekdays"`         // 1-7 = 周一~周日（freq=week 生效）
	MonthDays        IDList   `db:"month_days" json:"month_days"`     // 1-31（freq=month 生效）
	TaskTime         string   `json:"task_time"`
	OwnerMode        string   `json:"owner_mode"`           // fixed=固定负责人，onduty=当天全部当班人
	OwnerIDs         IDList   `db:"owner_ids" json:"owner_ids"` // fixed 模式的负责人
	StartDate        string   `json:"start_date"`           // 间隔计算的锚点日期
	EndDate          *string  `json:"end_date"`             // 空 = 无限期
	Items            CodeList `json:"items"`                // 巡检类检查项标题
	SkipWeekend      bool     `db:"skip_weekend" json:"skip_weekend"` // 跳过周六周日
	SkipHoliday      bool     `db:"skip_holiday" json:"skip_holiday"` // 跳过节假日（holidays 表区间）
	ProjectID        *uint64  `json:"project_id,string"`
	EnvCode          string   `json:"env_code"`
	Active           bool     `json:"active"`
	Timestamps
	CreatedBy uint64     `json:"created_by,string"`
	UpdatedBy uint64     `json:"updated_by,string"`
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"-"`
}

type TaskHandover struct {
	ID         uint64    `json:"id,string"`
	TaskID     uint64    `json:"task_id,string"`
	FromUserID uint64    `json:"from_user_id,string"`
	ToUserID   uint64    `json:"to_user_id,string"`
	Reason     string    `json:"reason"`
	OperatedBy uint64    `json:"operated_by,string"`
	CreatedAt  time.Time `json:"created_at"`
}
