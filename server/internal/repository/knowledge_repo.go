package repository

import (
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/pkg/dbx"
)

// KnowledgeArticleCreate 是知识文章新建参数。
type KnowledgeArticleCreate struct {
	ArticleType    string
	Title          string
	Content        string
	Tags           string
	ProjectID      *uint64
	Category       string
	TemplateItemID *uint64
	AuthorID       uint64
	At             time.Time
}

// KnowledgeArticleEdit 是草稿态知识正文的编辑参数。
type KnowledgeArticleEdit struct {
	ArticleType    string
	Title          string
	Content        string
	Tags           string
	ProjectID      *uint64
	Category       string
	TemplateItemID *uint64
	At             time.Time
}

// KnowledgeDraftSave 是私有草稿的保存参数。
type KnowledgeDraftSave struct {
	ArticleID      uint64
	AuthorID       uint64
	Title          string
	ArticleType    string
	Tags           string
	Content        string
	Category       string
	TemplateItemID *uint64
	Version        int
	At             time.Time
}

// KnowledgePublish 是知识发布参数。
type KnowledgePublish struct {
	ArticleID      uint64
	Title          string
	Content        string
	Tags           string
	Category       string
	ArticleType    string
	TemplateItemID *uint64
	Version        int
	NextVersion    int
	At             time.Time
}

// KnowledgeVersionEntry 是知识版本落库参数。
type KnowledgeVersionEntry struct {
	ArticleID   uint64
	VersionNo   int
	Title       string
	ArticleType string
	Tags        string
	Content     string
	Summary     string
	ActorID     uint64
	ActorName   string
	At          time.Time
}

func (r *Repository) FindKnowledgeArticle(id uint64) (entity.KnowledgeArticle, error) {
	var it entity.KnowledgeArticle
	err := r.Get(&it, "SELECT * FROM knowledge_articles WHERE id = ? AND deleted_at IS NULL", id)
	return it, err
}

func (r *Repository) FindKnowledgeDraft(articleID, authorID uint64) (entity.KnowledgeDraft, error) {
	var draft entity.KnowledgeDraft
	err := r.Get(&draft, "SELECT * FROM knowledge_drafts WHERE article_id = ? AND author_id = ? LIMIT 1",
		articleID, authorID)
	return draft, err
}

func (r *Repository) FindKnowledgeVersion(articleID uint64, versionNo int) (entity.KnowledgeVersion, error) {
	var ver entity.KnowledgeVersion
	err := r.Get(&ver, "SELECT * FROM knowledge_versions WHERE article_id = ? AND version_no = ? LIMIT 1",
		articleID, versionNo)
	return ver, err
}

func (r *Repository) InsertKnowledgeArticle(p KnowledgeArticleCreate) (uint64, error) {
	return dbx.InsertID(r.DB, `INSERT INTO knowledge_articles
		(article_type, title, content, tags, project_id, category, template_item_id, status,
		 author_id, current_version, created_at, updated_at, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ArticleType, p.Title, p.Content, p.Tags, p.ProjectID, p.Category, p.TemplateItemID, "draft",
		p.AuthorID, 0, p.At, p.At, 0)
}

func (r *Repository) UpdateKnowledgeArticleDraft(id uint64, p KnowledgeArticleEdit) error {
	_, err := r.Exec(`UPDATE knowledge_articles SET article_type = ?, title = ?, content = ?, tags = ?,
		project_id = ?, category = ?, template_item_id = ?, updated_at = ? WHERE id = ?`,
		p.ArticleType, p.Title, p.Content, p.Tags, p.ProjectID, p.Category, p.TemplateItemID, p.At, id)
	return err
}

func (r *Repository) InsertKnowledgeDraft(p KnowledgeDraftSave) error {
	_, err := r.Exec(`INSERT INTO knowledge_drafts
		(article_id, author_id, title, article_type, tags, content, category, template_item_id, version, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ArticleID, p.AuthorID, p.Title, p.ArticleType, p.Tags, p.Content, p.Category, p.TemplateItemID,
		p.Version, p.At)
	return err
}

func (r *Repository) UpdateKnowledgeDraft(id uint64, p KnowledgeDraftSave) error {
	_, err := r.Exec(`UPDATE knowledge_drafts SET title = ?, article_type = ?, tags = ?, content = ?,
		category = ?, template_item_id = ?, version = ?, updated_at = ? WHERE id = ?`,
		p.Title, p.ArticleType, p.Tags, p.Content, p.Category, p.TemplateItemID, p.Version, p.At, id)
	return err
}

func (r *Repository) UpdateKnowledgePublishTx(tx *sqlx.Tx, p KnowledgePublish) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE knowledge_articles SET title = ?, content = ?, tags = ?, category = ?,
		article_type = ?, template_item_id = ?, status = ?, published_at = ?, current_version = ?,
		version = ?, updated_at = ? WHERE id = ?`),
		p.Title, p.Content, p.Tags, p.Category, p.ArticleType, p.TemplateItemID, "published", p.At,
		p.NextVersion, p.Version, p.At, p.ArticleID)
	return err
}

func (r *Repository) InsertKnowledgeVersionTx(tx *sqlx.Tx, v KnowledgeVersionEntry) error {
	_, err := tx.Exec(tx.Rebind(`INSERT INTO knowledge_versions
		(article_id, version_no, title, article_type, tags, content, summary, actor_id, actor_name, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		v.ArticleID, v.VersionNo, v.Title, v.ArticleType, v.Tags, v.Content, v.Summary,
		v.ActorID, v.ActorName, v.At)
	return err
}

func (r *Repository) DeleteKnowledgeDraftTx(tx *sqlx.Tx, id uint64) error {
	_, err := tx.Exec(tx.Rebind("DELETE FROM knowledge_drafts WHERE id = ?"), id)
	return err
}

// UpdateKnowledgeRestoreTx 把历史版本内容回写为新的已发布版本。
func (r *Repository) UpdateKnowledgeRestoreTx(tx *sqlx.Tx, articleID uint64, title, content, tags, articleType string,
	version, nextVersion int, at time.Time) error {
	_, err := tx.Exec(tx.Rebind(`UPDATE knowledge_articles SET title = ?, content = ?, tags = ?,
		article_type = ?, status = ?, published_at = ?, current_version = ?, version = ?, updated_at = ?
		WHERE id = ?`),
		title, content, tags, articleType, "published", at, nextVersion, version, at, articleID)
	return err
}

func (r *Repository) SoftDeleteKnowledge(id uint64, at time.Time) error {
	_, err := r.Exec("UPDATE knowledge_articles SET deleted_at = ? WHERE id = ?", at, id)
	return err
}

func (r *Repository) DeleteKnowledgeDraftsByArticle(articleID uint64) error {
	_, err := r.Exec("DELETE FROM knowledge_drafts WHERE article_id = ?", articleID)
	return err
}
