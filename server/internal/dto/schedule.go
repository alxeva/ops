package dto

import "ops-server/internal/domain/entity"

// PlanRow 是排班计划列表的读模型。
type PlanRow struct {
	entity.SchedulePlan
	User      UserBrief    `json:"user"`
	Users     []UserBrief  `json:"users"`
	Shift     entity.Shift `json:"shift"`
	State     string       `json:"state"`
	StateText string       `json:"state_text"`
}

// PlanInput 是排班计划保存入参。
type PlanInput struct {
	ID          uint64   `json:"id,string"`
	Name        string   `json:"name"`
	UserIDs     []string `json:"user_ids"`
	ShiftID     string   `json:"shift_id"`
	Freq        string   `json:"freq"`
	Weekdays    []int    `json:"weekdays"`
	Interval    int      `json:"interval"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"`
	SkipHoliday bool     `json:"skip_holiday"`
	SkipWeekend bool     `json:"skip_weekend"`
	Enabled     bool     `json:"enabled"`
	Version     int      `json:"version"`
	Note        string   `json:"note"`
}

// PendingLeave 是待审批请假的人员与班次标识。
type PendingLeave struct {
	UserID  uint64
	ShiftID uint64
}

// CalendarDay 是日历中的日期信息。
type CalendarDay struct {
	Date        string `json:"date"`
	Weekday     int    `json:"weekday"`
	Label       string `json:"label"`
	IsToday     bool   `json:"is_today"`
	IsHoliday   bool   `json:"is_holiday"`
	HolidayName string `json:"holiday_name,omitempty"`
	IsWeekend   bool   `json:"is_weekend"`
}

// CalendarEntry 是日历单元格中的一条当班记录。
type CalendarEntry struct {
	Shift        entity.Shift `json:"shift"`
	User         UserBrief    `json:"user"`
	PlannedUser  *UserBrief   `json:"planned_user,omitempty"`
	Source       string       `json:"source"`
	Status       string       `json:"status"`
	LeaveID      *uint64      `json:"leave_id,string,omitempty"`
	LeaveStart   string       `json:"leave_start,omitempty"`
	LeaveEnd     string       `json:"leave_end,omitempty"`
	LeaveReason  string       `json:"leave_reason,omitempty"`
	PendingLeave bool         `json:"pending_leave"`
	Adjusted     bool         `json:"adjusted"`
	AdjustNote   string       `json:"adjust_note,omitempty"`
}

// CalendarCell 是日历中某个人员某天的单元格。
type CalendarCell struct {
	Date    string          `json:"date"`
	Entries []CalendarEntry `json:"entries"`
}

// CalendarRow 是日历中的一行（一个人员一周）。
type CalendarRow struct {
	User  UserBrief      `json:"user"`
	Cells []CalendarCell `json:"cells"`
}

// CalendarResult 是排班日历整页响应。
type CalendarResult struct {
	WeekStart string        `json:"week_start"`
	WeekEnd   string        `json:"week_end"`
	Days      []CalendarDay `json:"days"`
	Rows      []CalendarRow `json:"rows"`
	CanAdjust bool          `json:"can_adjust"`
}

// CellDetail 是日历单元格详情响应。
type CellDetail struct {
	Date       string          `json:"date"`
	User       UserBrief       `json:"user"`
	Entries    []CalendarEntry `json:"entries"`
	CanAdjust  bool            `json:"can_adjust"`
	AdjustNote string          `json:"adjust_note,omitempty"`
}

// AdjustInput 是当班调整入参。
type AdjustInput struct {
	Date       string `json:"date"`
	Action     string `json:"action"`
	ShiftID    string `json:"shift_id"`
	FromUserID string `json:"from_user_id"`
	ToUserID   string `json:"to_user_id"`
	Reason     string `json:"reason"`
}

// HolidayInput 是节假日保存入参。
type HolidayInput struct {
	ID        uint64 `json:"id,string"`
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Version   int    `json:"version"`
}
