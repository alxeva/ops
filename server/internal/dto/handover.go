package dto

import "time"

// HandoverPreview 是人员交接范围预览统计。
type HandoverPreview struct {
	Tasks        int64 `json:"tasks"`
	Incidents    int64 `json:"incidents"`
	Projects     int64 `json:"projects"`
	Plans        int64 `json:"plans"`
	Improvements int64 `json:"improvements"`
	Total        int64 `json:"total"`
}

// HandoverInput 是执行人员交接的入参。
type HandoverInput struct {
	FromUserID    string   `json:"from_user_id"`
	ToUserID      string   `json:"to_user_id"`
	Type          string   `json:"type"`
	EffectiveDate string   `json:"effective_date"`
	Scopes        []string `json:"scopes"`
	Description   string   `json:"description"`
	DisableFrom   bool     `json:"disable_from"`
}

// HandoverStat 是交接转移数量统计。
type HandoverStat struct {
	Tasks        int64 `json:"tasks"`
	Incidents    int64 `json:"incidents"`
	Projects     int64 `json:"projects"`
	Plans        int64 `json:"plans"`
	Improvements int64 `json:"improvements"`
}

// HandoverRow 是交接记录列表的读模型。
type HandoverRow struct {
	ID            uint64       `json:"id,string"`
	HandoverNo    string       `json:"handover_no"`
	FromUser      UserBrief    `json:"from_user"`
	ToUser        UserBrief    `json:"to_user"`
	Type          string       `json:"type"`
	EffectiveDate string       `json:"effective_date"`
	Stat          HandoverStat `json:"stat"`
	Description   string       `json:"description"`
	DisabledFrom  bool         `json:"disabled_from"`
	CreatedAt     time.Time    `json:"created_at"`
}
