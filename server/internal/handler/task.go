package handler

import (
	"github.com/gin-gonic/gin"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/response"
)

func (h *Handler) ListTasks(c *gin.Context) {
	page, size := pageParams(c)
	q := dto.TaskQuery{
		Status:    c.Query("status"),
		Category:  c.Query("category"),
		ProjectID: queryID(c, "project_id"),
		Assignee:  queryID(c, "assignee"),
		Date:      c.Query("date"),
		DateFrom:  c.Query("date_from"),
		DateTo:    c.Query("date_to"),
		Keyword:   c.Query("keyword"),
		Mine:      boolQuery(c, "mine"),
		Page:      page,
		Size:      size,
		All:       c.Query("all") == "true",
	}
	list, total, counts := h.Q.ListFor(h.user(c), q)
	if q.All {
		page, size = 1, len(list)
	}
	res := paged(list, total, page, size)
	res["counts"] = counts
	response.OK(c, res)
}

func (h *Handler) TaskStats(c *gin.Context) {
	response.OK(c, h.Q.Stats(h.user(c), queryID(c, "project_id")))
}

func (h *Handler) TaskDetail(c *gin.Context) {
	id := pathID(c, "id")
	res, err := h.Q.Get(id)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) TaskKnowledge(c *gin.Context) {
	response.OK(c, h.Q.RecommendKnowledgeForTask(pathID(c, "id")))
}

func (h *Handler) UpdateTaskItem(c *gin.Context) {
	var in dto.ItemInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Tasks.UpdateItem(h.user(c), pathID(c, "id"), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ResetTaskItem(c *gin.Context) {
	if err := h.S.Tasks.ResetItem(h.user(c), pathID(c, "id"), pathID(c, "itemId")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) CreateTaskIncident(c *gin.Context) {
	var in dto.TaskIncidentInput
	if !h.bind(c, &in) {
		return
	}
	in.TaskID = pathID(c, "id")
	in.ItemID = pathID(c, "itemId")
	id, err := h.S.Incidents.CreateFromTask(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) UnlinkTaskIncident(c *gin.Context) {
	if err := h.S.Tasks.UnlinkIncident(h.user(c), pathID(c, "id"), pathID(c, "itemId")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) CompleteTask(c *gin.Context) {
	if err := h.S.Tasks.Complete(h.user(c), pathID(c, "id"), ""); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// CompleteOperationTask 保存操作类任务的整段执行结果并直接关单。
func (h *Handler) CompleteOperationTask(c *gin.Context) {
	var in dto.OperationResultInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Tasks.Complete(h.user(c), pathID(c, "id"), in.Result); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) CancelTask(c *gin.Context) {
	var req struct {
		Reason string `json:"reason"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Tasks.Cancel(h.user(c), pathID(c, "id"), req.Reason); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) HandoverTask(c *gin.Context) {
	var req struct {
		ToUserID string `json:"to_user_id"`
		Reason   string `json:"reason"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Tasks.Handover(h.user(c), pathID(c, "id"), parseUint(req.ToUserID), req.Reason); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) CreatePlanTask(c *gin.Context) {
	var in dto.PlanTaskInput
	if !h.bind(c, &in) {
		return
	}
	id, err := h.S.Tasks.CreatePlan(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) GenerateTasks(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = dateutil.Today()
	}
	from, to := c.Query("from"), c.Query("to")
	if from != "" && to != "" {
		count, err := h.S.Tasks.GenerateWindow(from, to)
		if err != nil {
			fail(c, err)
			return
		}
		response.OK(c, gin.H{"created": count})
		return
	}
	count, err := h.S.Tasks.GenerateForDate(date)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"created": count})
}

// ---------- 周期计划模板 ----------

func (h *Handler) ListPlanTemplates(c *gin.Context) {
	response.OK(c, h.S.Tasks.ListPlanTemplates())
}

// PlanTemplateInstances 读取周期计划模板信息与执行历史，供任务详情页展示与启停。
func (h *Handler) PlanTemplateInstances(c *gin.Context) {
	tpl, err := h.Q.Repo.PlanTemplateByID(pathID(c, "id"))
	if err != nil {
		fail(c, apperr.NotFound("周期任务模板不存在"))
		return
	}
	instances := h.Q.PlanTemplateInstances(tpl.ID, 50)
	response.OK(c, gin.H{"template": tpl, "instances": instances, "next_run": h.S.Tasks.PlanTemplateNextRun(tpl)})
}

func (h *Handler) SavePlanTemplate(c *gin.Context) {
	var in dto.PlanTemplateInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	id, err := h.S.Tasks.SavePlanTemplate(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) PlanTemplateStatus(c *gin.Context) {
	var req struct {
		Active bool `json:"active"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Tasks.SetPlanTemplateStatus(h.user(c), pathID(c, "id"), req.Active); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeletePlanTemplate(c *gin.Context) {
	if err := h.S.Tasks.DeletePlanTemplate(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ---------- 巡检模板 ----------

func (h *Handler) ListTemplates(c *gin.Context) {
	response.OK(c, h.Q.ListTemplates(c.Query("keyword"), queryID(c, "project_id"), boolQuery(c, "active_only")))
}

func (h *Handler) SaveTemplate(c *gin.Context) {
	var in dto.TemplateInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	id, err := h.S.Templates.Save(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) TemplateStatus(c *gin.Context) {
	var req struct {
		Active bool `json:"active"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Templates.SetStatus(h.user(c), pathID(c, "id"), req.Active); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeleteTemplate(c *gin.Context) {
	if err := h.S.Templates.Delete(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func parseUint(raw string) uint64 {
	var v uint64
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0
		}
		v = v*10 + uint64(ch-'0')
	}
	return v
}

func (h *Handler) Missing(c *gin.Context) {
	fail(c, apperr.NotFound("接口不存在"))
}
