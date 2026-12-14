package dto

import (
	"time"

	"ops-server/internal/domain/entity"
)

// IncidentRow 是故障列表/详情的读模型。
type IncidentRow struct {
	ID                 uint64      `json:"id,string"`
	IncidentNo         string      `json:"incident_no"`
	Title              string      `json:"title"`
	Level              string      `json:"level"`
	Category           string      `json:"category"`
	CategoryName       string      `json:"category_name"`
	Scope              string      `json:"scope"`
	Tags               []string    `json:"tags,omitempty"`
	Description        string      `json:"description"`
	ProjectID          uint64      `json:"project_id,string,omitempty"`
	ProjectName        string      `json:"project_name,omitempty"`
	EnvCode            string      `json:"env_code"`
	Status             string      `json:"status"`
	Reporter           UserBrief   `json:"reporter"`
	Owner              UserBrief   `json:"owner"`
	OwnerIDs           []uint64    `json:"owner_ids,omitempty"`
	Owners             []UserBrief `json:"owners,omitempty"`
	Source             string      `json:"source"`
	Attribution        string      `json:"attribution"`
	AttributionName    string      `json:"attribution_name"`
	OpsResponsible     bool        `json:"ops_responsible"`
	CreatedAt          time.Time   `json:"created_at"`
	ClosedAt           *time.Time  `json:"closed_at"`
	FirstResponseAt    *time.Time  `json:"first_response_at"`
	ResponseMinutes    *int        `json:"response_minutes"`
	CloseMinutes       *int        `json:"close_minutes"`
	SLAResponseMinutes *int        `json:"sla_response_minutes"`
	ResponseOK         *bool       `json:"response_ok"`
	ReopenCount        int         `json:"reopen_count"`
	AlertName          string      `json:"alert_name"`
	SourceTaskID       *uint64     `json:"source_task_id,string,omitempty"`
	Version            int         `json:"version"`
}

// IncidentQuery 是故障列表的筛选条件。
type IncidentQuery struct {
	Status       string
	Level        string
	ProjectID    uint64
	NoProject    bool
	Category     string
	NoCategory   bool
	SourceTaskID uint64
	Keyword      string
	Mine         bool
	All          bool
	Page         int
	Size         int
	DateFrom     string
	DateTo       string
}

// IncidentStats 故障角标：只受项目筛选影响，与列表的等级/分类/状态筛选无关。
type IncidentStats struct {
	Total    int64 `json:"total"`
	Unclosed int64 `json:"unclosed"`
	P1       int64 `json:"p1"`
	Closed   int64 `json:"closed"`
}

// IncidentTimelineRow 是故障时间线条目。
type IncidentTimelineRow struct {
	entity.IncidentTimeline
}

// IncidentDetail 是故障详情整页读模型。
type IncidentDetail struct {
	Incident         IncidentRow           `json:"incident"`
	Timeline         []IncidentTimelineRow `json:"timeline"`
	SimilarIncidents []IncidentRow         `json:"similar_incidents"`
	SimilarTotal     int64                 `json:"similar_total"`
}

// IncidentInput 故障登记入参。
type IncidentInput struct {
	Title       string   `json:"title"`
	Level       string   `json:"level"`
	Category    string   `json:"category"`
	Scope       string   `json:"scope"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	ProjectID   string   `json:"project_id"`
	EnvCode     string   `json:"env_code"`
	OwnerID     string   `json:"owner_id"`
}

// TaskIncidentInput 巡检异常转故障单入参。
type TaskIncidentInput struct {
	TaskID      uint64   `json:"task_id,string"`
	ItemID      uint64   `json:"item_id,string"`
	Title       string   `json:"title"`
	Level       string   `json:"level"`
	Category    string   `json:"category"`
	Scope       string   `json:"scope"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
}

// NoteInput 故障跟进入参。
type NoteInput struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

// CloseInput 故障关闭入参。
type CloseInput struct {
	Reason      string `json:"reason"`
	Actions     string `json:"actions"`
	RootCause   string `json:"root_cause"`
	Attribution string `json:"attribution"`
}
