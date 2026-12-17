package entity

import "time"

type Timestamps struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// User 人员与账号。
type User struct {
	ID           uint64     `json:"id,string"`
	EmpNo        string     `json:"emp_no"`
	Name         string     `json:"name"`
	Email        *string    `json:"email"`
	Phone        string     `json:"phone"`
	Role         string     `json:"role"`
	TeamID       *uint64    `json:"team_id,string"`
	PasswordHash string     `json:"-"`
	Status       string     `json:"status"`
	LoginFailCnt int        `json:"login_fail_cnt"`
	LockedUntil  *time.Time `json:"locked_until"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	Version      int        `json:"version"`
	Timestamps
	DeletedAt *time.Time `json:"-"`
}

func (User) TableName() string { return "sys_user" }

type Team struct {
	ID          uint64 `json:"id,string"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Timestamps
	DeletedAt *time.Time `json:"-"`
}

type Shift struct {
	ID        uint64 `json:"id,string"`
	Name      string `json:"name"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Color     string `json:"color"`
	Timestamps
	DeletedAt *time.Time `json:"-"`
}

type Holiday struct {
	ID        uint64 `json:"id,string"`
	Name      string `json:"name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	CreatedBy uint64 `json:"created_by,string"`
	UpdatedBy uint64 `json:"updated_by,string"`
	Version   int    `json:"version"`
	Timestamps
}

type DictItem struct {
	ID       uint64 `json:"id,string"`
	DictType string `json:"dict_type"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Remark   string `json:"remark"`
	Extra    string `json:"extra"`
	SortNo   int    `json:"sort_no"`
	Enabled  bool   `json:"enabled"`
	Usage    int64  `db:"usage_count" json:"usage"`
	Timestamps
}

type SLAPolicy struct {
	ID              uint64  `json:"id,string"`
	Level           string  `json:"level"`
	ResponseMinutes int     `json:"response_minutes"`
	ResolveMinutes  int     `json:"resolve_minutes"`
	Enabled         bool    `json:"enabled"`
	UpdatedBy       *uint64 `json:"updated_by,string"`
	Timestamps
}

type KPIWeight struct {
	ID              uint64  `json:"id,string"`
	TaskRate        int     `json:"task_rate"`
	MissRate        int     `json:"miss_rate"`
	ResponseRate    int     `json:"response_rate"`
	ImprovementRate int     `json:"improvement_rate"`
	AttendanceRate  int     `json:"attendance_rate"`
	BonusWeight     int     `json:"bonus_weight"` // 贡献加分百分比系数：100 = 1.00 倍
	UpdatedBy       *uint64 `json:"updated_by,string"`
	Timestamps
}

type SeqCounter struct {
	ID        uint64 `json:"id,string"`
	BizType   string `json:"biz_type"`
	Period    string `json:"period"`
	CurrentNo uint64 `json:"current_no"`
}

type AuditLog struct {
	ID           uint64    `json:"id,string"`
	TraceID      string    `json:"trace_id"`
	OperatorID   *uint64   `json:"operator_id,string"`
	OperatorName string    `json:"operator_name"`
	Action       string    `json:"action"`
	ObjectType   string    `json:"object_type"`
	ObjectID     string    `json:"object_id"`
	Detail       string    `json:"detail"`
	IP           string    `json:"ip"`
	UserAgent    string    `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_log" }

type JobRun struct {
	ID           uint64     `json:"id,string"`
	JobType      string     `json:"job_type"`
	BizDate      string     `json:"biz_date"`
	Status       string     `json:"status"`
	Attempt      int        `json:"attempt"`
	AffectedRows int        `json:"affected_rows"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	ErrorMsg     string     `json:"error_msg"`
	ErrorStack   string     `json:"error_stack"`
	TraceID      string     `json:"trace_id"`
	Timestamps
}

// JobRunAttempt 记录后台任务每一次执行（尝试）的明细，用于展示重试历史。
type JobRunAttempt struct {
	ID           uint64     `json:"id,string"`
	RunID        *uint64    `json:"run_id,string"`
	JobType      string     `json:"job_type"`
	BizDate      string     `json:"biz_date"`
	Attempt      int        `json:"attempt"`
	Status       string     `json:"status"`
	AffectedRows int        `json:"affected_rows"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	ErrorMsg     string     `json:"error_msg"`
	ErrorStack   string     `json:"error_stack"`
	CreatedAt    *time.Time `json:"created_at"`
}

// JobLock 基于数据库的分布式锁，避免多实例重复执行后台任务。
type JobLock struct {
	LockName  string    `json:"lock_name"`
	Owner     string    `json:"owner"`
	ExpiresAt time.Time `json:"expires_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (JobLock) TableName() string { return "job_lock" }
