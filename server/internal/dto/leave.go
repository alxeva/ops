package dto

import "ops-server/internal/domain/entity"

// LeaveBackupView 是请假单上的顶班安排。
type LeaveBackupView struct {
	Date       string    `json:"date"`
	BackupUser UserBrief `json:"backup_user"`
}

// LeaveRow 是请假列表/详情的读模型。
type LeaveRow struct {
	entity.LeaveRequest
	User     UserBrief         `json:"user"`
	Shift    entity.Shift      `json:"shift"`
	Backups  []LeaveBackupView `json:"backups"`
	Approver *UserBrief        `json:"approver,omitempty"`
}

// LeaveQuery 是请假列表的筛选条件。
type LeaveQuery struct {
	Status string
	// Statuses 多状态筛选（如 approved,rejected,revoked），优先于 Status。
	Statuses []string
	UserID   uint64
	Mine     bool
	// DateFrom/DateTo 按请假区间与 [date_from, date_to] 重叠筛选。
	DateFrom string
	DateTo   string
	Page     int
	Size     int
	// All 为 true 时按业务条件取回全部记录，不做分页截断。
	All bool
	// ScopeAll 供审批中心查看全部人员记录；普通“我的请假”查询仍按本人/顶班范围过滤。
	ScopeAll bool
	// SkipCount 仅取列表、不需要总条数时置 true，省掉一次 count 查询。
	SkipCount bool
}

// LeaveInput 是发起请假入参。
type LeaveInput struct {
	UserID    string `json:"user_id"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	ShiftID   string `json:"shift_id"`
	Mode      string `json:"mode"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Reason    string `json:"reason"`
}

// BackupInput 是审批时指定某天的顶班人。
type BackupInput struct {
	Date         string `json:"date"`
	BackupUserID string `json:"backup_user_id"`
}

// ApproveInput 是请假审批入参。
type ApproveInput struct {
	Backups []BackupInput `json:"backups"`
	Comment string        `json:"comment"`
}

// ApproveResult 是请假审批结果。
type ApproveResult struct {
	MovedTasks     int `json:"moved_tasks"`
	CancelledTasks int `json:"cancelled_tasks"`
	VacancyDates   int `json:"vacancy_dates"`
}
