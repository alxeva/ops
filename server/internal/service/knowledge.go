package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/state"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dbx"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/query"
	"ops-server/internal/repository"
)

type KnowledgeService struct{ base }

func NewKnowledgeService(repo *repository.Repository) *KnowledgeService {
	return &KnowledgeService{base{repo: repo}}
}

// 对外类型统一由 dto 定义，业务层只保留别名，避免页面模型散落。
type (
	KnowledgeRow    = dto.KnowledgeRow
	KnowledgeQuery  = dto.KnowledgeQuery
	KnowledgeDetail = dto.KnowledgeDetail
	KnowledgeInput  = dto.KnowledgeInput
	SaveResult      = dto.SaveResult
	KnowledgeRec    = dto.KnowledgeRec
)

func (s *KnowledgeService) List(q KnowledgeQuery) []KnowledgeRow {
	rows, _ := query.New(s.repo).ListKnowledge(principal.Principal{}, q)
	return rows
}

// RecommendForTask 按任务与检查项推荐巡检知识。
func (s *KnowledgeService) RecommendForTask(taskID uint64) []KnowledgeRec {
	return query.New(s.repo).RecommendKnowledgeForTask(taskID)
}

// RecommendForIncident 按故障归类与项目推荐处置知识。
func (s *KnowledgeService) RecommendForIncident(incidentID uint64) []KnowledgeRec {
	return query.New(s.repo).RecommendKnowledgeForIncident(incidentID)
}

func (s *KnowledgeService) Save(p principal.Principal, in KnowledgeInput) (*SaveResult, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Content) == "" {
		return nil, apperr.BadRequest("标题与内容不能为空")
	}
	if in.ArticleType != "project" && in.ArticleType != "incident" && in.ArticleType != "inspection" {
		return nil, apperr.BadRequest("知识类型不合法")
	}
	tags, _ := json.Marshal(in.Tags)
	tagStr := string(tags)
	var projID *uint64
	if pid := parseID(in.ProjectID); pid > 0 {
		projID = &pid
	}
	var tplItem *uint64
	if tid := parseID(in.TemplateItemID); tid > 0 {
		tplItem = &tid
	}
	if in.ID == 0 {
		now := time.Now()
		id, err := s.repo.InsertKnowledgeArticle(repository.KnowledgeArticleCreate{
			ArticleType: in.ArticleType, Title: in.Title, Content: in.Content, Tags: tagStr,
			ProjectID: projID, Category: in.Category, TemplateItemID: tplItem, AuthorID: p.UserID, At: now,
		})
		if err != nil {
			return nil, err
		}
		s.audit(p, "knowledge.create", "knowledge", uintToString(id), in)
		return &SaveResult{ID: id, IsDraft: true}, nil
	}
	it, err := s.repo.FindKnowledgeArticle(in.ID)
	if err != nil {
		return nil, apperr.NotFound("知识不存在")
	}
	if it.AuthorID != p.UserID && !p.IsManager() {
		return nil, apperr.Forbidden("只能编辑本人创建的知识")
	}
	if in.Version > 0 && it.Version != in.Version {
		return nil, apperr.VersionConflict("知识已被他人更新，请刷新后重试")
	}
	now := time.Now()
	if it.Status == "draft" {
		if err := s.repo.UpdateKnowledgeArticleDraft(it.ID, repository.KnowledgeArticleEdit{
			ArticleType: in.ArticleType, Title: in.Title, Content: in.Content, Tags: tagStr,
			ProjectID: projID, Category: in.Category, TemplateItemID: tplItem, At: now,
		}); err != nil {
			return nil, err
		}
		s.audit(p, "knowledge.update", "knowledge", uintToString(it.ID), in)
		return &SaveResult{ID: it.ID, IsDraft: true}, nil
	}
	// 已发布：编辑保存为作者私有草稿
	draft, err := s.repo.FindKnowledgeDraft(it.ID, p.UserID)
	draftSave := repository.KnowledgeDraftSave{
		ArticleID: it.ID, AuthorID: p.UserID, Title: in.Title, ArticleType: in.ArticleType, Tags: tagStr,
		Content: in.Content, Category: in.Category, TemplateItemID: tplItem, Version: it.CurrentVersion, At: now,
	}
	switch {
	case dbx.IsNoRows(err):
		if err := s.repo.InsertKnowledgeDraft(draftSave); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		if err := s.repo.UpdateKnowledgeDraft(draft.ID, draftSave); err != nil {
			return nil, err
		}
	}
	s.audit(p, "knowledge.draft.save", "knowledge", uintToString(it.ID), nil)
	return &SaveResult{ID: it.ID, IsDraft: true}, nil
}

// Publish 发布草稿或应用已发布知识的私有草稿。
func (s *KnowledgeService) Publish(p principal.Principal, id uint64, note string) error {
	it, err := s.repo.FindKnowledgeArticle(id)
	if err != nil {
		return apperr.NotFound("知识不存在")
	}
	if it.AuthorID != p.UserID && !p.IsManager() {
		return apperr.Forbidden("只能发布本人创建的知识")
	}
	draft, derr := s.repo.FindKnowledgeDraft(id, p.UserID)
	hasDraft := derr == nil
	title, content, tags, category, atype, tplItem := it.Title, it.Content, it.Tags, it.Category, it.ArticleType, it.TemplateItemID
	if hasDraft {
		title, content, tags, category, atype, tplItem = draft.Title, draft.Content, draft.Tags, draft.Category, draft.ArticleType, draft.TemplateItemID
	}
	if strings.TrimSpace(title) == "" || strings.TrimSpace(content) == "" {
		return apperr.BadRequest("标题与内容不能为空")
	}
	if it.Status == "published" && !hasDraft {
		return apperr.Conflict("没有待发布的修改")
	}
	if err := state.Knowledge.Must(it.Status, "published"); err != nil && it.Status != "published" {
		return apperr.Rule(err.Error())
	}
	now := time.Now()
	newVersion := it.CurrentVersion + 1
	summary := strings.TrimSpace(strings.Join(strings.Split(content, "\n")[:minInt(3, len(strings.Split(content, "\n")))], " "))
	if len([]rune(summary)) > 120 {
		summary = string([]rune(summary)[:120])
	}
	err = s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if err := s.repo.UpdateKnowledgePublishTx(tx, repository.KnowledgePublish{
			ArticleID: id, Title: title, Content: content, Tags: tags, Category: category,
			ArticleType: atype, TemplateItemID: tplItem, Version: it.Version + 1,
			NextVersion: newVersion, At: now,
		}); err != nil {
			return err
		}
		if err := s.repo.InsertKnowledgeVersionTx(tx, repository.KnowledgeVersionEntry{
			ArticleID: id, VersionNo: newVersion, Title: title, ArticleType: atype, Tags: tags,
			Content: content, Summary: summary, ActorID: p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		if hasDraft {
			if err := s.repo.DeleteKnowledgeDraftTx(tx, draft.ID); err != nil {
				return err
			}
		}
		return s.auditTx(tx, p, "knowledge.publish", "knowledge", uintToString(id),
			map[string]interface{}{"version": newVersion, "note": note})
	})
	return err
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *KnowledgeService) Delete(p principal.Principal, id uint64) error {
	it, err := s.repo.FindKnowledgeArticle(id)
	if err != nil {
		return apperr.NotFound("知识不存在")
	}
	if it.Status == "published" && !p.IsManager() {
		return apperr.Forbidden("已发布知识仅主管或管理员可删除")
	}
	if it.Status != "published" && it.AuthorID != p.UserID && !p.IsManager() {
		return apperr.Forbidden("无权删除该知识")
	}
	if err := s.repo.SoftDeleteKnowledge(id, time.Now()); err != nil {
		return err
	}
	_ = s.repo.DeleteKnowledgeDraftsByArticle(id)
	s.audit(p, "knowledge.delete", "knowledge", uintToString(id), map[string]string{"title": it.Title})
	return nil
}

func (s *KnowledgeService) Restore(p principal.Principal, id uint64, versionNo int) error {
	it, err := s.repo.FindKnowledgeArticle(id)
	if err != nil {
		return apperr.NotFound("知识不存在")
	}
	if it.AuthorID != p.UserID && !p.IsManager() {
		return apperr.Forbidden("只能操作本人创建的知识")
	}
	ver, err := s.repo.FindKnowledgeVersion(id, versionNo)
	if err != nil {
		return apperr.NotFound("历史版本不存在")
	}
	now := time.Now()
	newVersion := it.CurrentVersion + 1
	return s.tx(context.Background(), func(tx *sqlx.Tx) error {
		if err := s.repo.UpdateKnowledgeRestoreTx(tx, id, ver.Title, ver.Content, ver.Tags, ver.ArticleType,
			it.Version+1, newVersion, now); err != nil {
			return err
		}
		if err := s.repo.InsertKnowledgeVersionTx(tx, repository.KnowledgeVersionEntry{
			ArticleID: id, VersionNo: newVersion, Title: ver.Title, ArticleType: ver.ArticleType,
			Tags: ver.Tags, Content: ver.Content, Summary: ver.Summary, ActorID: p.UserID, ActorName: p.Name, At: now,
		}); err != nil {
			return err
		}
		return s.auditTx(tx, p, "knowledge.restore", "knowledge", uintToString(id),
			map[string]int{"from_version": versionNo})
	})
}
