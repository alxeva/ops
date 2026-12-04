package handler

import (
	"github.com/gin-gonic/gin"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/response"
)

func (h *Handler) ListKnowledge(c *gin.Context) {
	page, size := pageParams(c)
	q := dto.KnowledgeQuery{
		Type:           c.Query("type"),
		ProjectID:      queryID(c, "project_id"),
		TemplateItemID: queryID(c, "template_item_id"),
		Status:         c.Query("status"),
		Category:       c.Query("category"),
		Keyword:        c.Query("keyword"),
		Mine:           boolQuery(c, "mine"),
		Page:           page,
		Size:           size,
		All:            c.Query("all") == "true",
	}
	if q.All {
		q.Page, q.Size = 0, 0
	}
	list, total := h.Q.ListKnowledge(h.user(c), q)
	if q.All {
		page, size = 1, len(list)
	}
	response.OK(c, paged(list, total, page, size))
}

func (h *Handler) KnowledgeDetail(c *gin.Context) {
	res, err := h.Q.GetKnowledge(h.user(c), pathID(c, "id"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) SaveKnowledge(c *gin.Context) {
	var in dto.KnowledgeInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	res, err := h.S.Knowledge.Save(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) PublishKnowledge(c *gin.Context) {
	var req struct {
		Note string `json:"note"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
		fail(c, err)
		return
	}
	if err := h.S.Knowledge.Publish(h.user(c), pathID(c, "id"), req.Note); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeleteKnowledge(c *gin.Context) {
	if err := h.S.Knowledge.Delete(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) RestoreKnowledge(c *gin.Context) {
	if err := h.S.Knowledge.Restore(h.user(c), pathID(c, "id"), queryInt(c, "version", 0)); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) RecommendKnowledge(c *gin.Context) {
	if taskID := queryID(c, "task_id"); taskID > 0 {
		response.OK(c, h.Q.RecommendKnowledgeForTask(taskID))
		return
	}
	if incidentID := queryID(c, "incident_id"); incidentID > 0 {
		response.OK(c, h.Q.RecommendKnowledgeForIncident(incidentID))
		return
	}
	response.OK(c, []interface{}{})
}

// ---------- 项目 ----------

func (h *Handler) ListProjects(c *gin.Context) {
	response.OK(c, h.Q.ListProjects(c.Query("status"), c.Query("keyword")))
}

func (h *Handler) ProjectDetail(c *gin.Context) {
	res, err := h.Q.GetProjectDetail(pathID(c, "id"), h.user(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) SaveProject(c *gin.Context) {
	var in dto.ProjectInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	id, err := h.S.Projects.Save(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}
