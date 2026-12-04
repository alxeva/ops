package entity

import "time"

type ReportDailyStat struct {
	ID             uint64    `json:"id,string"`
	StatDate       string    `json:"stat_date"`
	DimType        string    `json:"dim_type"`
	DimID          string    `json:"dim_id"`
	Metrics        string    `json:"metrics"`
	TaskRate       *float64  `json:"task_rate"`
	DutyRate       *float64  `json:"duty_rate"`
	RespRate       *float64  `json:"resp_rate"`
	ImpRate        *float64  `json:"imp_rate"`
	IncTotal       int       `json:"inc_total"`
	Missed         int       `json:"missed"`
	OnDuty         int       `json:"on_duty"`
	Fingerprint    string    `json:"fingerprint"`
	CaliberVersion string    `json:"caliber_version"`
	RecalcCount    int       `json:"recalc_count"`
	ComputedAt     time.Time `json:"computed_at"`
}

type KPIPeriodStat struct {
	ID             uint64    `json:"id,string"`
	PeriodType     string    `json:"period_type"`
	Period         string    `json:"period"`
	ProjectID      uint64    `json:"project_id,string"`
	UserID         uint64    `json:"user_id,string"`
	RawJSON        string    `json:"raw_json"`
	ScoreJSON      string    `json:"score_json"`
	WeightJSON     string    `json:"weight_json"`
	TotalScore     float64   `json:"total_score"`
	Bonus          float64   `json:"bonus"`
	Fingerprint    string    `json:"fingerprint"`
	CaliberVersion string    `json:"caliber_version"`
	RecalcCount    int       `json:"recalc_count"`
	ComputedAt     time.Time `json:"computed_at"`
}

type StatDirtyRange struct {
	ID          uint64     `json:"id,string"`
	StartDate   string     `json:"start_date"`
	EndDate     string     `json:"end_date"`
	Reason      string     `json:"reason"`
	SourceType  string     `json:"source_type"`
	SourceID    *uint64    `json:"source_id,string"`
	CreatedAt   time.Time  `json:"created_at"`
	ProcessedAt *time.Time `json:"processed_at"`
}
