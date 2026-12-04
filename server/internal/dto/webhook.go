package dto

import "time"

type WebhookTokenRow struct {
	ID            uint64     `json:"id,string"`
	ProjectID     uint64     `json:"project_id,string"`
	ProjectName   string     `json:"project_name"`
	EnvCode       string     `json:"env_code"`
	Masked        string     `json:"masked"`
	Enabled       bool       `json:"enabled"`
	CreatedAt     time.Time  `json:"created_at"`
	CreatedByName string     `json:"created_by_name"`
	RevokedAt     *time.Time `json:"revoked_at"`
}

type WebhookLogRow struct {
	ID          uint64    `json:"id,string"`
	ProjectID   uint64    `json:"project_id,string,omitempty"`
	ProjectName string    `json:"project_name,omitempty"`
	EnvCode     string    `json:"env_code"`
	AlertName   string    `json:"alert_name"`
	Instance    string    `json:"instance"`
	Severity    string    `json:"severity"`
	StartsAt    string    `json:"starts_at"`
	Result      string    `json:"result"`
	IncidentID  *uint64   `json:"incident_id,string,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type IngestResult struct {
	Accepted   int      `json:"accepted"`
	Duplicated int      `json:"duplicated"`
	Ignored    int      `json:"ignored"`
	Incidents  []uint64 `json:"incident_ids"`
}
