package handler

import (
	"github.com/gin-gonic/gin"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/response"
)

func (h *Handler) ListIncidents(c *gin.Context) {
	page, size := pageParams(c)
	q := dto.IncidentQuery{
		Status:       c.Query("status"),
		Level:        c.Query("level"),
		ProjectID:    queryID(c, "project_id"),
		Category:     c.Query("category"),
		SourceTaskID: queryID(c, "source_task_id"),
		Keyword:      c.Query("keyword"),
		Mine:         boolQuery(c, "mine"),
		DateFrom:     c.Query("date_from"),
		DateTo:       c.Query("date_to"),
		Page:         page,
		Size:         size,
		All:          c.Query("all") == "true",
	}
	if q.All {
		q.Page, q.Size = 0, 0
	}
	u := h.user(c)
	// 值班员只能看到自己负责或登记的故障；主管/管理员可见全部
	if !u.IsManager() {
		q.Mine = true
	}
	list, total := h.Q.ListIncidents(u, q)
	if q.All {
		page, size = 1, len(list)
	}
	res := paged(list, total, page, size)
	if c.Query("with_stats") != "false" {
		res["stats"] = h.Q.IncidentStats(u, q.ProjectID)
	}
	response.OK(c, res)
}

func (h *Handler) IncidentDetail(c *gin.Context) {
	d, err := h.Q.GetIncident(pathID(c, "id"))
	if err != nil {
		fail(c, err)
		return
	}
	u := h.user(c)
	if !u.IsManager() && d.Incident.Owner.ID != u.UserID && d.Incident.Reporter.ID != u.UserID {
		fail(c, apperr.Forbidden("只能查看本人相关的故障单"))
		return
	}
	response.OK(c, d)
}

func (h *Handler) CreateIncident(c *gin.Context) {
	var in dto.IncidentInput
	if !h.bind(c, &in) {
		return
	}
	id, err := h.S.Incidents.Create(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) AddIncidentNote(c *gin.Context) {
	var in dto.NoteInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Incidents.AddNote(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) CloseIncident(c *gin.Context) {
	var in dto.CloseInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Incidents.Close(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ReopenIncident(c *gin.Context) {
	var req struct {
		Reason string `json:"reason"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Incidents.Reopen(h.user(c), pathID(c, "id"), req.Reason); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ReviseAttribution(c *gin.Context) {
	var req struct {
		Attribution string `json:"attribution"`
		Reason      string `json:"reason"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Incidents.ReviseAttribution(h.user(c), pathID(c, "id"), req.Attribution, req.Reason); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) HandoverIncident(c *gin.Context) {
	var req struct {
		ToUserID string `json:"to_user_id"`
		Reason   string `json:"reason"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Incidents.Handover(h.user(c), pathID(c, "id"), parseUint(req.ToUserID), req.Reason); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) IncidentImprovement(c *gin.Context) {
	var in dto.ImprovementInput
	if !h.bind(c, &in) {
		return
	}
	in.SourceIncidentID = c.Param("id")
	id, err := h.S.Improvements.Create(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

// ---------- 改进计划 ----------

func (h *Handler) ListImprovements(c *gin.Context) {
	page, size := pageParams(c)
	q := dto.ImprovementQuery{
		Status:           c.Query("status"),
		ProjectID:        queryID(c, "project_id"),
		Mine:             boolQuery(c, "mine"),
		Keyword:          c.Query("keyword"),
		SourceIncidentID: queryID(c, "source_incident_id"),
		SourceTaskID:     queryID(c, "source_task_id"),
		Page:             page,
		Size:             size,
		All:              c.Query("all") == "true",
	}
	if q.All {
		q.Page, q.Size = 0, 0
	}
	list, total := h.Q.ListImprovements(h.user(c), q)
	if q.All {
		page, size = 1, len(list)
	}
	res := paged(list, total, page, size)
	if c.Query("with_stats") != "false" {
		res["stats"] = h.Q.ImprovementStats(h.user(c), q)
	}
	response.OK(c, res)
}

func (h *Handler) ImprovementDetail(c *gin.Context) {
	res, err := h.Q.GetImprovement(pathID(c, "id"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) CreateImprovement(c *gin.Context) {
	var in dto.ImprovementInput
	if !h.bind(c, &in) {
		return
	}
	id, err := h.S.Improvements.Create(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) UpdateImprovement(c *gin.Context) {
	var in dto.ImprovementInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Improvements.Resubmit(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ApproveImprovement(c *gin.Context) {
	var in dto.ApproveImpInput
	if err := c.ShouldBindJSON(&in); err != nil && err.Error() != "EOF" {
		fail(c, err)
		return
	}
	if err := h.S.Improvements.Approve(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) RejectImprovement(c *gin.Context) {
	var req struct {
		Comment string `json:"comment"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Improvements.Reject(h.user(c), pathID(c, "id"), req.Comment); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) AddImprovementLog(c *gin.Context) {
	var in dto.ProgressInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Improvements.AddProgress(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}
