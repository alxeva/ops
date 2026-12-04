package dto

import "time"

// ImprovementRow 是改进项列表/详情的读模型。
type ImprovementRow struct {
	ID               uint64     `json:"id,string"`
	ImprovementNo    string     `json:"improvement_no"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	RootCause        string     `json:"root_cause"`
	Measure          string     `json:"measure"`
	ProjectID        uint64     `json:"project_id,string"`
	ProjectName      string     `json:"project_name"`
	Priority         string     `json:"priority"`
	DueDate          string     `json:"due_date"`
	Status           string     `json:"status"`
	Submitter        UserBrief  `json:"submitter"`
	Owner            *UserBrief `json:"owner,omitempty"`
	Reviewer         *UserBrief `json:"reviewer,omitempty"`
	SubmittedAt      time.Time  `json:"submitted_at"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	ReviewNote       string     `json:"review_note"`
	VerifyConclusion string     `json:"verify_conclusion"`
	Overdue          bool       `json:"overdue"`
	SourceIncidentID *uint64    `json:"source_incident_id,string,omitempty"`
	SourceTaskID     *uint64    `json:"source_task_id,string,omitempty"`
	SourceTaskNo     string     `json:"source_task_no,omitempty"`
	SourceTaskTitle  string     `json:"source_task_title,omitempty"`
	Version          int        `json:"version"`
	CreatedAt        time.Time  `json:"created_at"`
}

// ImprovementLogRow 是改进项推进日志。
type ImprovementLogRow struct {
	ID         uint64    `json:"id,string"`
	LogType    string    `json:"log_type"`
	Content    string    `json:"content"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	ActorName  string    `json:"actor_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// ImprovementDetail 是改进项详情整页读模型。
type ImprovementDetail struct {
	Improvement ImprovementRow      `json:"improvement"`
	Logs        []ImprovementLogRow `json:"logs"`
}

// ImprovementQuery 是改进项列表的筛选条件。
type ImprovementQuery struct {
	Status    string
	ProjectID uint64
	Mine      bool
	Keyword   string
	All       bool
	Page      int
	Size      int
	// SkipCount 仅取列表、不需要总条数时置 true，省掉一次 count 查询。
	SkipCount bool

	SourceIncidentID uint64
	SourceTaskID     uint64
}

// ImprovementStats 改进角标：只受项目与 mine 筛选影响，与列表的状态/关键字筛选无关。
type ImprovementStats struct {
	Pending int64 `json:"pending"`
	Ongoing int64 `json:"ongoing"`
	Done    int64 `json:"done"`
	Overdue int64 `json:"overdue"`
}

// ImprovementInput 改进项创建/重新提交入参。
type ImprovementInput struct {
	ID               uint64 `json:"id,string"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	RootCause        string `json:"root_cause"`
	Measure          string `json:"measure"`
	ProjectID        string `json:"project_id"`
	Priority         string `json:"priority"`
	DueDate          string `json:"due_date"`
	OwnerID          string `json:"owner_id"`
	SourceIncidentID string `json:"source_incident_id"`
}

// ApproveImpInput 改进项审批入参。
type ApproveImpInput struct {
	OwnerID string `json:"owner_id"`
	DueDate string `json:"due_date"`
	Comment string `json:"comment"`
}

// ProgressInput 改进项推进入参。
type ProgressInput struct {
	Content    string `json:"content"`
	Status     string `json:"status"`
	DueDate    string `json:"due_date"`
	Conclusion string `json:"conclusion"`
}
