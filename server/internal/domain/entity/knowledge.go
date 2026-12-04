package entity

import "time"

type KnowledgeArticle struct {
	ID             uint64     `json:"id,string"`
	ArticleType    string     `json:"article_type"`
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	Tags           string     `json:"tags"`
	ProjectID      *uint64    `json:"project_id,string"`
	Category       string     `json:"category"`
	TemplateItemID *uint64    `json:"template_item_id,string"`
	Status         string     `json:"status"`
	AuthorID       uint64     `json:"author_id,string"`
	PublishedAt    *time.Time `json:"published_at"`
	CurrentVersion int        `json:"current_version"`
	Timestamps
	Version   int        `json:"version"`
	DeletedAt *time.Time `json:"-"`
}

type KnowledgeVersion struct {
	ID          uint64    `json:"id,string"`
	ArticleID   uint64    `json:"article_id,string"`
	VersionNo   int       `json:"version_no"`
	Title       string    `json:"title"`
	ArticleType string    `json:"article_type"`
	Tags        string    `json:"tags"`
	Content     string    `json:"content"`
	Summary     string    `json:"summary"`
	ActorID     uint64    `json:"actor_id,string"`
	ActorName   string    `json:"actor_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type KnowledgeDraft struct {
	ID             uint64    `json:"id,string"`
	ArticleID      uint64    `json:"article_id,string"`
	AuthorID       uint64    `json:"author_id,string"`
	Title          string    `json:"title"`
	ArticleType    string    `json:"article_type"`
	Tags           string    `json:"tags"`
	Content        string    `json:"content"`
	Category       string    `json:"category"`
	TemplateItemID *uint64   `json:"template_item_id,string"`
	Version        int       `json:"version"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WebhookToken struct {
	ID          uint64     `json:"id,string"`
	ProjectID   uint64     `json:"project_id,string"`
	EnvCode     string     `json:"env_code"`
	TokenPrefix string     `json:"token_prefix"`
	TokenTail   string     `json:"token_tail"`
	TokenHash   string     `json:"-"`
	Enabled     bool       `json:"enabled"`
	CreatedBy   uint64     `json:"created_by,string"`
	CreatedAt   time.Time  `json:"created_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
}

type WebhookLog struct {
	ID         uint64    `json:"id,string"`
	ProjectID  *uint64   `json:"project_id,string"`
	EnvCode    string    `json:"env_code"`
	AlertName  string    `json:"alert_name"`
	Instance   string    `json:"instance"`
	Severity   string    `json:"severity"`
	StartsAt   string    `json:"starts_at"`
	Result     string    `json:"result"`
	IncidentID *uint64   `json:"incident_id,string"`
	Payload    string    `json:"payload"`
	CreatedAt  time.Time `json:"created_at"`
}

type Handover struct {
	ID            uint64    `json:"id,string"`
	HandoverNo    string    `json:"handover_no"`
	FromUserID    uint64    `json:"from_user_id,string"`
	ToUserID      uint64    `json:"to_user_id,string"`
	HandoverType  string    `json:"handover_type"`
	EffectiveDate string    `json:"effective_date"`
	Scopes        string    `json:"scopes"`
	StatJSON      string    `json:"stat_json"`
	Description   string    `json:"description"`
	DisabledFrom  bool      `json:"disabled_from"`
	OperatedBy    uint64    `json:"operated_by,string"`
	CreatedAt     time.Time `json:"created_at"`
}

type HandoverItem struct {
	ID         uint64    `json:"id,string"`
	HandoverID uint64    `json:"handover_id,string"`
	ObjectType string    `json:"object_type"`
	ObjectID   uint64    `json:"object_id,string"`
	FromUserID uint64    `json:"from_user_id,string"`
	ToUserID   uint64    `json:"to_user_id,string"`
	CreatedAt  time.Time `json:"created_at"`
}
