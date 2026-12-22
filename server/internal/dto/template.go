package dto

import "time"

// TemplateItemView 是模板检查项读模型。
type TemplateItemView struct {
	ID       uint64 `json:"id,string"`
	Title    string `json:"title"`
	Required bool   `json:"required"`
	SortNo   int    `json:"sort_no"`
}

// PlanTemplateRow 是周期性计划任务模板列表读模型。
type PlanTemplateRow struct {
	ID               uint64      `json:"id,string"`
	Title            string      `json:"title"`
	Category         string      `json:"category"`
	Description      string      `json:"description"`
	Freq             string      `json:"freq"`
	IntervalVal      int         `json:"interval_val"`
	Weekdays         []uint64    `json:"weekdays"`
	MonthDays        []uint64    `json:"month_days"`
	TaskTime         string      `json:"task_time"`
	OwnerMode        string      `json:"owner_mode"`
	Owners           []UserBrief `json:"owners"`
	StartDate        string      `json:"start_date"`
	EndDate          *string     `json:"end_date"`
	Items            []string    `json:"items"`
	ItemCount        int         `json:"item_count"`
	SkipWeekend      bool        `json:"skip_weekend"`
	SkipHoliday      bool        `json:"skip_holiday"`
	ProjectID        uint64      `json:"project_id,string,omitempty"`
	ProjectName      string      `json:"project_name,omitempty"`
	EnvCode          string      `json:"env_code"`
	Active           bool        `json:"active"`
	Version          int         `json:"version"`
	UpdatedAt        time.Time   `json:"updated_at"`
}

// TemplateRow 是巡检模板列表读模型。
type TemplateRow struct {
	ID         uint64             `json:"id,string"`
	Name       string             `json:"name"`
	Freq       string             `json:"freq"`
	ShiftIDs   []uint64           `json:"shift_ids"`  // 适用班次；空 = 全部班次
	ShiftNames []string           `json:"shift_names"`
	Owners     []UserBrief        `json:"owners"` // 指定责任人；空 = 当班人共担
	ProjectID  uint64             `json:"project_id,string,omitempty"`
	ProjectName string            `json:"project_name,omitempty"`
	EnvCode    string             `json:"env_code"`
	Active     bool               `json:"active"`
	Items      []TemplateItemView `json:"items"`
	ItemCount  int                `json:"item_count"`
	Version    int                `json:"version"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

// TemplateItemInput 是模板检查项入参。
type TemplateItemInput struct {
	Title    string `json:"title"`
	Required bool   `json:"required"`
}

// TemplateInput 是模板保存入参。
type TemplateInput struct {
	ID       uint64              `json:"id,string"`
	Name     string              `json:"name"`
	Freq     string              `json:"freq"`
	ShiftIDs []string            `json:"shift_ids"` // 适用班次；空 = 全部班次
	OwnerIDs []string            `json:"owner_ids"` // 指定责任人；空 = 当班人共担
	ProjectID string            `json:"project_id"`
	EnvCode   string            `json:"env_code"`
	Active    bool              `json:"active"`
	Items     []TemplateItemInput `json:"items"`
	Version   int               `json:"version"`
}
