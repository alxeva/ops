package entity

import (
	"strconv"
	"strings"
	"time"

	"ops-server/internal/pkg/dateutil"
)

type SchedulePlan struct {
	ID          uint64 `json:"id,string"`
	Name        string `json:"name"`
	UserIDs     IDList `db:"user_ids" json:"-"`
	ShiftID     uint64 `json:"shift_id,string"`
	Freq        string `json:"freq"`
	Weekdays    string `json:"weekdays"`
	Interval    int    `db:"repeat_interval" json:"interval"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	SkipHoliday bool   `json:"skip_holiday"`
	SkipWeekend bool   `json:"skip_weekend"`
	Enabled     bool   `json:"enabled"`
	Timestamps
	CreatedBy uint64     `json:"created_by,string"`
	UpdatedBy uint64     `json:"updated_by,string"`
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"-"`
}

// MemberIDs 返回计划成员。
func (p SchedulePlan) MemberIDs() []uint64 {
	return p.UserIDs
}

// RepeatInterval 返回重复间隔，未配置或非法值按 1 处理。
func (p SchedulePlan) RepeatInterval() int {
	if p.Interval < 1 {
		return 1
	}
	return p.Interval
}

// ActiveOn 判断计划在指定日期是否排班，只按重复规则计算，不含节假日/周末跳过。
// 锚点为生效开始日期：每 x 天从 start_date 起算；每 x 周按从 start_date 开始的 7 天为一块，
// 只有第 0、x、2x… 块内选中的星期才排班，保证开始日期之后的第一个匹配星期就能排上。
func (p SchedulePlan) ActiveOn(date string) bool {
	if p.StartDate == "" || date < p.StartDate {
		return false
	}
	step := p.RepeatInterval()
	if p.Freq == "weekly" {
		weekday := strconv.Itoa(dateutil.Weekday(date))
		matched := false
		for _, part := range strings.Split(p.Weekdays, ",") {
			if strings.TrimSpace(part) == weekday {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
		if step == 1 {
			return true
		}
		weeks := dateutil.DaysDiff(p.StartDate, date) / 7
		return weeks >= 0 && weeks%step == 0
	}
	// 非每周重复按「每 x 天」处理
	if step == 1 {
		return true
	}
	diff := dateutil.DaysDiff(p.StartDate, date)
	return diff >= 0 && diff%step == 0
}

type ScheduleEntry struct {
	ID            uint64  `json:"id,string"`
	EntryDate     string  `json:"entry_date"`
	UserID        uint64  `json:"user_id,string"`
	PlannedUserID uint64  `json:"planned_user_id,string"`
	ShiftID       uint64  `json:"shift_id,string"`
	PlanID        *uint64 `json:"plan_id,string"`
	Source        string  `json:"source"`
	Status        string  `json:"status"`
	LeaveID       *uint64 `json:"leave_id,string"`
	AdjustID      *uint64 `json:"adjust_id,string"`
	Timestamps
}

// DutyCheckin 当日签到：实到出勤依据；date+user+shift 唯一，source 区分自动/手动。
type DutyCheckin struct {
	ID          uint64    `db:"id" json:"id,string"`
	CheckinDate string    `db:"checkin_date" json:"checkin_date"`
	UserID      uint64    `db:"user_id" json:"user_id,string"`
	ShiftID     uint64    `db:"shift_id" json:"shift_id,string"`
	Source      string    `db:"source" json:"source"`
	CheckedAt   time.Time `db:"checked_at" json:"checked_at"`
}

type DutyAdjustment struct {
	ID             uint64    `json:"id,string"`
	AdjustDate     string    `json:"adjust_date"`
	Action         string    `json:"action"`
	ShiftID        uint64    `json:"shift_id,string"`
	PlanID         *uint64   `json:"plan_id,string"`
	FromUserID     *uint64   `json:"from_user_id,string"`
	ToUserID       *uint64   `json:"to_user_id,string"`
	Reason         string    `json:"reason"`
	BeforeSnapshot string    `json:"before_snapshot"`
	AfterSnapshot  string    `json:"after_snapshot"`
	OperatorID     uint64    `json:"operator_id,string"`
	CreatedAt      time.Time `json:"created_at"`
}

type ScheduleHistory struct {
	ID             uint64    `json:"id,string"`
	BizType        string    `json:"biz_type"`
	Action         string    `json:"action"`
	BizDate        string    `json:"biz_date"`
	TargetID       string    `json:"target_id"`
	TargetLabel    string    `json:"target_label"`
	BeforeSnapshot string    `json:"before_snapshot"`
	AfterSnapshot  string    `json:"after_snapshot"`
	Note           string    `json:"note"`
	OperatorID     uint64    `json:"operator_id,string"`
	OperatorName   string    `json:"operator_name"`
	CreatedAt      time.Time `json:"created_at"`
}

type LeaveRequest struct {
	ID         uint64  `json:"id,string"`
	UserID     uint64  `json:"user_id,string"`
	StartDate  string  `json:"start_date"`
	EndDate    string  `json:"end_date"`
	ShiftID    uint64  `json:"shift_id,string"`
	Mode       string  `json:"mode"`
	StartTime  string  `json:"start_time"`
	EndTime    string  `json:"end_time"`
	Reason     string  `json:"reason"`
	Status     string  `json:"status"`
	ApproverID *uint64 `json:"approver_id,string"`
	DecidedAt  string  `json:"decided_at"`
	Comment    string  `json:"comment"`
	RevokedAt  string  `json:"revoked_at"`
	Timestamps
	Version int `json:"version"`
}

type LeaveBackup struct {
	ID           uint64    `json:"id,string"`
	LeaveID      uint64    `json:"leave_id,string"`
	LeaveDate    string    `json:"leave_date"`
	ShiftID      uint64    `json:"shift_id,string"`
	BackupUserID uint64    `json:"backup_user_id,string"`
	CreatedAt    time.Time `json:"created_at"`
}
