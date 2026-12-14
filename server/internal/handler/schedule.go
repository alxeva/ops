package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/dateutil"
	"ops-server/internal/pkg/response"
	"ops-server/internal/service"
)

func (h *Handler) ScheduleCalendar(c *gin.Context) {
	week := c.Query("week_start")
	res, err := h.Q.Calendar(week, h.user(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) ScheduleCell(c *gin.Context) {
	res, err := h.Q.CellDetail(c.Query("date"), queryID(c, "user_id"), h.user(c))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

// CheckinToday 手动签到：为当天实际在班的班次补签，返回新增条数。
func (h *Handler) CheckinToday(c *gin.Context) {
	n, err := h.S.Sched.CheckinToday(h.user(c).UserID)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"checked": n})
}

func (h *Handler) ListPlans(c *gin.Context) {
	response.OK(c, h.Q.ListPlans())
}

func (h *Handler) SavePlan(c *gin.Context) {
	var in service.PlanInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	newID, err := h.S.Sched.SavePlan(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": newID})
}

func (h *Handler) PlanStatus(c *gin.Context) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Sched.SetPlanStatus(h.user(c), pathID(c, "id"), req.Enabled); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeletePlan(c *gin.Context) {
	if err := h.S.Sched.DeletePlan(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) RebuildSchedule(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = dateutil.Today()
	}
	count, err := h.S.Sched.MaterializeDay(date)
	if err != nil {
		fail(c, err)
		return
	}
	moved, _ := h.S.Tasks.SyncDutyDate(date)
	if h.S.Incidents != nil {
		_, _ = h.S.Incidents.SyncOwnersByDuty("排班重建")
	}
	response.OK(c, gin.H{"entries": count, "synced_tasks": moved})
}

func (h *Handler) AdjustDuty(c *gin.Context) {
	var in service.AdjustInput
	if !h.bind(c, &in) {
		return
	}
	if err := h.S.Sched.Adjust(h.user(c), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ListAdjustments(c *gin.Context) {
	response.OK(c, h.Q.Adjustments(c.Query("date")))
}

func (h *Handler) ScheduleHistory(c *gin.Context) {
	bizType := c.Query("type")
	if bizType == "" {
		bizType = c.Query("biz_type")
	}
	response.OK(c, h.Q.History(bizType, queryInt(c, "limit", 50)))
}

func (h *Handler) ListHolidays(c *gin.Context) {
	items := h.Q.ListHolidays()
	year := strings.TrimSpace(c.Query("year"))
	if year == "" {
		response.OK(c, items)
		return
	}
	out := make([]interface{}, 0)
	for _, it := range items {
		if strings.HasPrefix(it.StartDate, year) || strings.HasPrefix(it.EndDate, year) {
			out = append(out, it)
		}
	}
	response.OK(c, out)
}

func (h *Handler) SaveHoliday(c *gin.Context) {
	var in service.HolidayInput
	if !h.bind(c, &in) {
		return
	}
	if id := pathID(c, "id"); id > 0 {
		in.ID = id
	}
	if err := h.S.Sched.SaveHoliday(h.user(c), in); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) DeleteHoliday(c *gin.Context) {
	if err := h.S.Sched.DeleteHoliday(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ListLeaves(c *gin.Context) {
	page, size := pageParams(c)
	q := service.LeaveQuery{
		Status: c.Query("status"),
		UserID: queryID(c, "user_id"),
		Mine:   boolQuery(c, "mine"),
		Page:   page,
		Size:   size,
		All:    c.Query("all") == "true",
	}
	if q.All {
		q.Page, q.Size = 0, 0
	}
	list, total := h.Q.ListLeaves(h.user(c), q)
	if q.All {
		page, size = 1, len(list)
	}
	response.OK(c, paged(list, total, page, size))
}

func (h *Handler) CreateLeave(c *gin.Context) {
	var in service.LeaveInput
	if !h.bind(c, &in) {
		return
	}
	id, err := h.S.Leaves.Create(h.user(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"id": id})
}

func (h *Handler) WithdrawLeave(c *gin.Context) {
	if err := h.S.Leaves.Withdraw(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) RevokeLeave(c *gin.Context) {
	if err := h.S.Leaves.Revoke(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) ApproveLeave(c *gin.Context) {
	var in service.ApproveInput
	if err := c.ShouldBindJSON(&in); err != nil && err.Error() != "EOF" {
		fail(c, apperr.BadRequest("请求参数格式不正确"))
		return
	}
	res, err := h.S.Leaves.Approve(h.user(c), pathID(c, "id"), in)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) RejectLeave(c *gin.Context) {
	var req struct {
		Comment string `json:"comment"`
	}
	if !h.bind(c, &req) {
		return
	}
	if err := h.S.Leaves.Reject(h.user(c), pathID(c, "id"), req.Comment); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) PendingLeaves(c *gin.Context) {
	page, size := pageParams(c)
	q := service.LeaveQuery{Status: "pending", All: c.Query("all") == "true", ScopeAll: true}
	if !q.All {
		q.Page, q.Size = page, size
	}
	list, total := h.Q.ListLeaves(h.user(c), q)
	if q.All {
		page, size = 1, len(list)
	}
	response.OK(c, paged(list, total, page, size))
}

func (h *Handler) ApprovalRecords(c *gin.Context) {
	page, size := pageParams(c)
	q := service.LeaveQuery{
		Status:   c.Query("status"),
		Statuses: queryCSV(c, "statuses"),
		UserID:   queryID(c, "user_id"),
		DateFrom: c.Query("date_from"),
		DateTo:   c.Query("date_to"),
		Page:     page,
		Size:     size,
		ScopeAll: true,
	}
	if q.Status == "" && len(q.Statuses) == 0 {
		q.Status = "approved"
	}
	list, total := h.Q.ListLeaves(h.user(c), q)
	response.OK(c, paged(list, total, page, size))
}
