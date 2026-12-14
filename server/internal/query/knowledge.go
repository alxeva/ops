package query

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/jmoiron/sqlx"

	"ops-server/internal/domain/entity"
	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/principal"
)

// knowledgeFields / knowledgeFrom 一次性 JOIN 人员/班组/项目/字典，避免逐条补名称。
// 拆开是为了让列表查询在字段末尾追加窗口计数后仍复用其余语句。
const knowledgeFields = `SELECT a.*,
		COALESCE(u.id, 0) AS author_uid,
		COALESCE(u.emp_no, '') AS author_emp_no,
		COALESCE(u.name, '') AS author_name,
		COALESCE(u.role, '') AS author_role,
		u.team_id AS author_team_id,
		COALESCE(t.name, '') AS author_team_name,
		COALESCE(p.name, '') AS project_name,
		COALESCE(d.name, '') AS category_name`

const knowledgeFrom = `
	FROM knowledge_articles a
	LEFT JOIN sys_user u ON u.id = a.author_id AND u.deleted_at IS NULL
	LEFT JOIN teams t ON t.id = u.team_id AND t.deleted_at IS NULL
	LEFT JOIN projects p ON p.id = a.project_id AND p.deleted_at IS NULL
	LEFT JOIN dict_items d ON d.dict_type = 'incident_category' AND d.code = a.category`

const knowledgeSelect = knowledgeFields + knowledgeFrom

type knowledgeArticleX struct {
	entity.KnowledgeArticle
	AuthorUID      uint64  `db:"author_uid"`
	AuthorEmpNo    string  `db:"author_emp_no"`
	AuthorName     string  `db:"author_name"`
	AuthorRole     string  `db:"author_role"`
	AuthorTeamID   *uint64 `db:"author_team_id"`
	AuthorTeamName string  `db:"author_team_name"`
	ProjectName    string  `db:"project_name"`
	CategoryName   string  `db:"category_name"`
	TotalCount     int64   `db:"total_count"`
}

func (x knowledgeArticleX) row(withContent bool) dto.KnowledgeRow {
	var teamID uint64
	if x.AuthorTeamID != nil {
		teamID = *x.AuthorTeamID
	}
	row := dto.KnowledgeRow{ID: x.ID, ArticleType: x.ArticleType, Title: x.Title, Tags: parseTags(x.Tags),
		Category: x.Category, CategoryName: x.CategoryName, TemplateItemID: x.TemplateItemID,
		Status: x.Status, Author: dto.UserBrief{ID: x.AuthorUID, EmpNo: x.AuthorEmpNo, Name: x.AuthorName,
			Role: x.AuthorRole, TeamID: teamID, Team: x.AuthorTeamName},
		PublishedAt: x.PublishedAt, CurrentVersion: x.CurrentVersion, UpdatedAt: x.UpdatedAt,
		ProjectName: x.ProjectName}
	if x.ProjectID != nil {
		row.ProjectID = *x.ProjectID
	}
	if withContent {
		row.Content = x.Content
	}
	return row
}

func parseTags(raw string) []string {
	var tags []string
	if raw == "" {
		return []string{}
	}
	if json.Unmarshal([]byte(raw), &tags) == nil {
		return tags
	}
	return []string{}
}

func knowledgeConds(p principal.Principal, in dto.KnowledgeQuery) conds {
	var c conds
	c.add("a.deleted_at IS NULL")
	if in.Type != "" {
		c.add("a.article_type = ?", in.Type)
	}
	if in.ProjectID > 0 {
		c.add("a.project_id = ?", in.ProjectID)
	}
	if in.TemplateItemID > 0 {
		c.add("a.template_item_id = ?", in.TemplateItemID)
	}
	if in.Status != "" {
		c.add("a.status = ?", in.Status)
	}
	if in.Category != "" {
		c.add("a.category = ?", in.Category)
	}
	if in.Keyword != "" {
		like := "%" + in.Keyword + "%"
		c.add("(a.title LIKE ? OR a.content LIKE ?)", like, like)
	}
	if in.Mine {
		c.add("a.author_id = ?", p.UserID)
	}
	if !p.IsManager() {
		// 未发布文章仅作者本人可见，主管/管理员可查看全部；与详情接口的可见性校验保持一致。
		c.add("(a.status = ? OR a.author_id = ?)", "published", p.UserID)
	}
	return c
}

// ListKnowledge 读取知识列表；空页时回退一次 COUNT，避免首屏无谓查询。
func (q *Queries) ListKnowledge(p principal.Principal, in dto.KnowledgeQuery) ([]dto.KnowledgeRow, int64) {
	c := knowledgeConds(p, in)
	where := c.where()

	tail := " ORDER BY a.status DESC, a.updated_at DESC"
	args := append([]interface{}{}, c.values()...)
	if in.All {
		if in.Size > 0 {
			tail += " LIMIT ?"
			args = append(args, in.Size)
		}
	} else {
		if in.Page <= 0 {
			in.Page = 1
		}
		if in.Size <= 0 {
			in.Size = 20
		}
		tail += " LIMIT ? OFFSET ?"
		args = append(args, in.Size, (in.Page-1)*in.Size)
	}
	var xrows []knowledgeArticleX
	// 窗口计数在 LIMIT 之前计算，All 分支同样能拿到总数；空页时回退一次 COUNT。
	var total int64
	err := q.selectx(&xrows, knowledgeFields+",\n\t\tCOUNT(*) OVER() AS total_count"+knowledgeFrom+where+tail, args...)
	if err == nil && len(xrows) > 0 {
		total = xrows[0].TotalCount
	} else if !in.All && in.Page > 1 {
		_ = q.getx(&total, "SELECT COUNT(*) FROM knowledge_articles a"+where, c.values()...)
	}
	out := make([]dto.KnowledgeRow, 0, len(xrows))
	for _, x := range xrows {
		out = append(out, x.row(false))
	}
	return out, total
}

// knowledgeChildren 批量取回版本与草稿，避免逐篇文章追加查询。
func (q *Queries) knowledgeChildren(ids []uint64, authorID uint64) (map[uint64][]entity.KnowledgeVersion, map[uint64]*entity.KnowledgeDraft) {
	versions := map[uint64][]entity.KnowledgeVersion{}
	drafts := map[uint64]*entity.KnowledgeDraft{}
	if len(ids) == 0 {
		return versions, drafts
	}
	if sqlText, args, err := sqlx.In("SELECT * FROM knowledge_versions WHERE article_id IN (?) ORDER BY version_no DESC", ids); err == nil {
		var vs []entity.KnowledgeVersion
		if q.selectx(&vs, sqlText, args...) == nil {
			for i := range vs {
				versions[vs[i].ArticleID] = append(versions[vs[i].ArticleID], vs[i])
			}
		}
	}
	if sqlText, args, err := sqlx.In("SELECT * FROM knowledge_drafts WHERE article_id IN (?) AND author_id = ?", ids, authorID); err == nil {
		var ds []entity.KnowledgeDraft
		if q.selectx(&ds, sqlText, args...) == nil {
			for i := range ds {
				drafts[ds[i].ArticleID] = &ds[i]
			}
		}
	}
	return versions, drafts
}

// GetKnowledge 读取知识详情整页，并校验草稿可见性。
func (q *Queries) GetKnowledge(p principal.Principal, id uint64) (*dto.KnowledgeDetail, error) {
	var x knowledgeArticleX
	if err := q.getx(&x, knowledgeSelect+" WHERE a.id = ? AND a.deleted_at IS NULL LIMIT 1", id); err != nil {
		return nil, apperr.NotFound("知识不存在")
	}
	if x.Status != "published" && x.AuthorID != p.UserID && !p.IsManager() {
		return nil, apperr.Forbidden("无权查看该知识草稿")
	}
	versions, drafts := q.knowledgeChildren([]uint64{id}, p.UserID)
	det := &dto.KnowledgeDetail{Article: x.row(true), Versions: versions[id],
		CanEdit: x.AuthorID == p.UserID || p.IsManager()}
	if det.Versions == nil {
		det.Versions = []entity.KnowledgeVersion{}
	}
	if draft := drafts[id]; draft != nil {
		det.Draft = &dto.KnowledgeRow{ID: x.ID, Title: draft.Title, ArticleType: draft.ArticleType,
			Tags: parseTags(draft.Tags), Category: draft.Category, TemplateItemID: draft.TemplateItemID,
			Content: draft.Content, Status: x.Status, UpdatedAt: draft.UpdatedAt, CurrentVersion: draft.Version}
	}
	return det, nil
}

// publishedArticles 读取全部已发布知识，供推荐打分。
func (q *Queries) publishedArticles() []knowledgeArticleX {
	var rows []knowledgeArticleX
	_ = q.selectx(&rows, knowledgeSelect+" WHERE a.status = ? AND a.deleted_at IS NULL", "published")
	return rows
}

// RecommendKnowledgeForTask 按任务与检查项推荐巡检知识。
func (q *Queries) RecommendKnowledgeForTask(taskID uint64) []dto.KnowledgeRec {
	// 任务与检查项合并为一条 SQL，避免详情页重复查询。
	var rows []struct {
		TaskTitle    string  `db:"task_title"`
		ProjectID    *uint64 `db:"project_id"`
		SourceItemID *uint64 `db:"source_item_id"`
		ItemTitle    string  `db:"item_title"`
	}
	if err := q.selectx(&rows, `SELECT t.title AS task_title, t.project_id AS project_id,
		i.source_item_id AS source_item_id, COALESCE(i.title, '') AS item_title
		FROM tasks t LEFT JOIN task_items i ON i.task_id = t.id WHERE t.id = ?`, taskID); err != nil || len(rows) == 0 {
		return []dto.KnowledgeRec{}
	}
	projectID := rows[0].ProjectID
	itemIDs := map[uint64]bool{}
	texts := []string{rows[0].TaskTitle}
	for _, it := range rows {
		if it.SourceItemID != nil {
			itemIDs[*it.SourceItemID] = true
		}
		if it.ItemTitle != "" {
			texts = append(texts, it.ItemTitle)
		}
	}
	// 该任务关联故障单的标签也参与命中，登记故障时选择/输入标签可召回同标签知识
	var incRows []struct {
		Tags string `db:"tags"`
	}
	_ = q.selectx(&incRows, "SELECT COALESCE(tags, '') AS tags FROM incidents WHERE source_task_id = ?", taskID)
	for _, ir := range incRows {
		texts = append(texts, parseTags(ir.Tags)...)
	}
	return q.rank(q.publishedArticles(), func(a entity.KnowledgeArticle) (int, []string) {
		score := 0
		reasons := []string{}
		if a.ArticleType == "inspection" {
			score += 20
			reasons = append(reasons, "巡检知识")
		}
		if a.TemplateItemID != nil && itemIDs[*a.TemplateItemID] {
			score += 100
			reasons = append(reasons, "命中检查项")
		}
		if projectID != nil && a.ProjectID != nil && *projectID == *a.ProjectID {
			score += 25
			reasons = append(reasons, "同项目")
		}
		kw := keywordHits(a.Title+" "+a.Tags, texts)
		if kw > 0 {
			score += kw * 10
			reasons = append(reasons, "标题/标签相关")
		}
		return score, reasons
	})
}

// RecommendKnowledgeForIncident 按故障归类、项目与标签推荐处置知识。
func (q *Queries) RecommendKnowledgeForIncident(incidentID uint64) []dto.KnowledgeRec {
	var inc entity.Incident
	if err := q.getx(&inc, "SELECT * FROM incidents WHERE id = ?", incidentID); err != nil {
		return []dto.KnowledgeRec{}
	}
	return q.rank(q.publishedArticles(), func(a entity.KnowledgeArticle) (int, []string) {
		score := 0
		reasons := []string{}
		if a.ArticleType == "incident" {
			score += 20
			reasons = append(reasons, "故障处置知识")
		}
		if a.Category != "" && a.Category == inc.Category {
			score += 100
			reasons = append(reasons, "同故障归类")
		}
		if inc.ProjectID != nil && a.ProjectID != nil && *inc.ProjectID == *a.ProjectID {
			score += 30
			reasons = append(reasons, "同项目")
		}
		// 故障标签与知识标签精确匹配（登记故障时可选择/输入标签）
		incTagSet := map[string]bool{}
		for _, t := range parseTags(inc.Tags) {
			incTagSet[strings.ToLower(t)] = true
		}
		tagHit := 0
		for _, t := range parseTags(a.Tags) {
			if incTagSet[strings.ToLower(t)] {
				tagHit++
			}
		}
		if tagHit > 0 {
			score += tagHit * 40
			reasons = append(reasons, "同标签")
		}
		kw := keywordHits(a.Title+" "+a.Tags, append([]string{inc.Title}, parseTags(inc.Tags)...))
		if kw > 0 {
			score += kw * 10
			reasons = append(reasons, "标题/标签相关")
		}
		return score, reasons
	})
}

func (q *Queries) rank(articles []knowledgeArticleX, scoreFn func(entity.KnowledgeArticle) (int, []string)) []dto.KnowledgeRec {
	out := []dto.KnowledgeRec{}
	for _, a := range articles {
		score, reasons := scoreFn(a.KnowledgeArticle)
		if score <= 0 {
			continue
		}
		out = append(out, dto.KnowledgeRec{Article: a.row(false), Score: score, Reasons: reasons})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Article.ID > out[j].Article.ID
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

func keywordHits(haystack string, needles []string) int {
	haystack = strings.ToLower(haystack)
	hits := 0
	seen := map[string]bool{}
	for _, n := range needles {
		for _, token := range strings.Fields(strings.ToLower(n)) {
			if len([]rune(token)) < 2 || seen[token] {
				continue
			}
			if strings.Contains(haystack, token) {
				hits++
				seen[token] = true
			}
		}
	}
	if hits > 3 {
		hits = 3
	}
	return hits
}
