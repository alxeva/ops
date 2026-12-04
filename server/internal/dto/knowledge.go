package dto

import (
	"time"

	"ops-server/internal/domain/entity"
)

// KnowledgeRow 是知识库列表/详情的读模型。
type KnowledgeRow struct {
	ID             uint64     `json:"id,string"`
	ArticleType    string     `json:"article_type"`
	Title          string     `json:"title"`
	Tags           []string   `json:"tags"`
	ProjectID      uint64     `json:"project_id,string,omitempty"`
	ProjectName    string     `json:"project_name,omitempty"`
	Category       string     `json:"category"`
	CategoryName   string     `json:"category_name"`
	TemplateItemID *uint64    `json:"template_item_id,string,omitempty"`
	Status         string     `json:"status"`
	Author         UserBrief  `json:"author"`
	PublishedAt    *time.Time `json:"published_at"`
	CurrentVersion int        `json:"current_version"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Content        string     `json:"content,omitempty"`
}

// KnowledgeQuery 是知识库列表的筛选条件。
type KnowledgeQuery struct {
	Type           string
	ProjectID      uint64
	TemplateItemID uint64
	Status         string
	Category       string
	Keyword        string
	Mine           bool
	All            bool
	Page           int
	Size           int
}

// KnowledgeDetail 是知识详情整页读模型。
type KnowledgeDetail struct {
	Article  KnowledgeRow              `json:"article"`
	Draft    *KnowledgeRow             `json:"draft,omitempty"`
	Versions []entity.KnowledgeVersion `json:"versions"`
	CanEdit  bool                      `json:"can_edit"`
}

// KnowledgeInput 知识保存入参。
type KnowledgeInput struct {
	ID             uint64   `json:"id,string"`
	ArticleType    string   `json:"article_type"`
	Title          string   `json:"title"`
	Content        string   `json:"content"`
	Tags           []string `json:"tags"`
	ProjectID      string   `json:"project_id"`
	Category       string   `json:"category"`
	TemplateItemID string   `json:"template_item_id"`
	Version        int      `json:"version"`
}

// SaveResult 知识保存结果。
type SaveResult struct {
	ID      uint64 `json:"id,string"`
	IsDraft bool   `json:"is_draft"`
}

// KnowledgeRec 知识推荐条目。
type KnowledgeRec struct {
	Article KnowledgeRow `json:"article"`
	Score   int          `json:"score"`
	Reasons []string     `json:"reasons"`
}
