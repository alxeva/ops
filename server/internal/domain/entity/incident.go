package entity

import "time"

type Incident struct {
	ID                  uint64     `json:"id,string"`
	IncidentNo          string     `json:"incident_no"`
	Title               string     `json:"title"`
	Level               string     `json:"level"`
	Category            string     `json:"category"`
	Scope               string     `json:"scope"`
	Tags                string     `json:"tags"`
	Description         string     `json:"description"`
	ProjectID           *uint64    `json:"project_id,string"`
	EnvCode             string     `json:"env_code"`
	Status              string     `json:"status"`
	ReporterID          uint64     `json:"reporter_id,string"`
	OwnerID             uint64     `json:"owner_id,string"`
	OwnerIDs            string     `db:"owner_ids" json:"-"`
	OwnerManual         bool       `db:"owner_manual" json:"-"`
	Source              string     `json:"source"`
	SourceTaskID        *uint64    `json:"source_task_id,string"`
	SourceItemID        *uint64    `json:"source_item_id,string"`
	ResolutionReason    string     `json:"resolution_reason"`
	ResolutionActions   string     `json:"resolution_actions"`
	ResolutionRootCause string     `json:"resolution_root_cause"`
	Attribution         string     `json:"attribution"`
	ClosedAt            *time.Time `json:"closed_at"`
	FirstResponseAt     *time.Time `json:"first_response_at"`
	ResponseMinutes     *int       `json:"response_minutes"`
	CloseMinutes        *int       `json:"close_minutes"`
	SLAResponseMinutes  *int       `json:"sla_response_minutes"`
	ResponseOK          *bool      `json:"response_ok"`
	ReopenCount         int        `json:"reopen_count"`
	DedupeKey           *string    `json:"dedupe_key"`
	AlertName           string     `json:"alert_name"`
	AlertInstance       string     `json:"alert_instance"`
	AlertSeverity       string     `json:"alert_severity"`
	AlertStartsAt       *time.Time `json:"alert_starts_at"`
	Timestamps
	CreatedBy uint64 `json:"created_by,string"`
	UpdatedBy uint64 `json:"updated_by,string"`
	Version   int    `json:"version"`
}

type IncidentTimeline struct {
	ID         uint64    `json:"id,string"`
	IncidentID uint64    `json:"incident_id,string"`
	EventType  string    `json:"event_type"`
	Content    string    `json:"content"`
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	ActorID    *uint64   `json:"actor_id,string"`
	ActorName  string    `json:"actor_name"`
	FromName   string    `json:"from_name"`
	ToName     string    `json:"to_name"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
}

type Improvement struct {
	ID               uint64     `json:"id,string"`
	ImprovementNo    string     `json:"improvement_no"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	RootCause        string     `json:"root_cause"`
	Measure          string     `json:"measure"`
	ProjectID        uint64     `json:"project_id,string"`
	Priority         string     `json:"priority"`
	DueDate          string     `json:"due_date"`
	Status           string     `json:"status"`
	SubmittedBy      uint64     `json:"submitted_by,string"`
	SubmittedAt      time.Time  `json:"submitted_at"`
	OwnerID          *uint64    `json:"owner_id,string"`
	ReviewedBy       *uint64    `json:"reviewed_by,string"`
	ReviewedAt       *time.Time `json:"reviewed_at"`
	ReviewNote       string     `json:"review_note"`
	VerifyConclusion string     `json:"verify_conclusion"`
	VerifiedAt       *time.Time `json:"verified_at"`
	FinishedAt       *time.Time `json:"finished_at"`
	ClosedAt         *time.Time `json:"closed_at"`
	SourceIncidentID *uint64    `json:"source_incident_id,string"`
	SourceTaskID     *uint64    `json:"source_task_id,string"`
	SourceItemID     *uint64    `json:"source_item_id,string"`
	Timestamps
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"-"`
}

type ImprovementLog struct {
	ID            uint64    `json:"id,string"`
	ImprovementID uint64    `json:"improvement_id,string"`
	LogType       string    `json:"log_type"`
	Content       string    `json:"content"`
	FromStatus    string    `json:"from_status"`
	ToStatus      string    `json:"to_status"`
	ActorID       uint64    `json:"actor_id,string"`
	ActorName     string    `json:"actor_name"`
	CreatedAt     time.Time `json:"created_at"`
}
