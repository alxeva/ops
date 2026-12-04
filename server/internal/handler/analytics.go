package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ops-server/internal/dto"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/pkg/response"
)

var whLog = logger.For("ops-server/handler/webhook")

func (h *Handler) Attribution(c *gin.Context) {
	days := queryInt(c, "range", 30)
	if c.Query("range") == "all" {
		days = 3650
	}
	res, err := h.Q.Attribution(days, queryID(c, "project_id"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) ReportQuery(c *gin.Context) {
	var req struct {
		Dim       string `json:"dim"`
		From      string `json:"from"`
		To        string `json:"to"`
		ProjectID string `json:"project_id"`
	}
	if !h.bind(c, &req) {
		return
	}
	res, err := h.Q.Report(req.Dim, req.From, req.To, parseUint(req.ProjectID))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) ReportTrend(c *gin.Context) {
	points, err := h.S.Analytics.Trend(c.Query("from"), c.Query("to"), queryID(c, "project_id"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, points)
}

func (h *Handler) KPI(c *gin.Context) {
	res, err := h.S.Analytics.KPI(c.Query("period_type"), c.Query("period"), queryID(c, "project_id"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) KPIDetail(c *gin.Context) {
	res, err := h.S.Analytics.KPIDetail(c.Query("period_type"), c.Query("period"), pathID(c, "userId"))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) KPITrend(c *gin.Context) {
	res, err := h.S.Analytics.KPITrend(c.Query("period_type"), queryID(c, "project_id"), queryID(c, "user_id"), queryInt(c, "periods", 6))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) StatRecalc(c *gin.Context) {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !h.bind(c, &req) {
		return
	}
	days, err := h.S.Analytics.RecalcRange(h.user(c), req.From, req.To)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"days": days})
}

func (h *Handler) StatDirtyRanges(c *gin.Context) {
	pending := c.Query("status") != "processed"
	response.OK(c, h.Q.DirtyRanges(pending))
}

func (h *Handler) StatMeta(c *gin.Context) {
	// 读取前先把待处理脏区间结算掉，保证概览与统计口径一致。
	_, _ = h.S.Analytics.ProcessDirty()
	response.OK(c, h.Q.StatMeta())
}

// LatestJobs 返回每个后台任务类型的最新一次执行状态。
func (h *Handler) LatestJobs(c *gin.Context) {
	response.OK(c, h.Q.JobRunsLatest())
}

// JobAttempts 返回某次执行的逐次尝试明细。
func (h *Handler) JobAttempts(c *gin.Context) {
	runID := queryID(c, "run_id")
	if runID == 0 {
		fail(c, apperr.BadRequest("run_id 不能为空"))
		return
	}
	response.OK(c, h.Q.JobRunAttempts(runID))
}

func (h *Handler) ListJobs(c *gin.Context) {
	page, size := pageParams(c)
	list, total := h.Q.JobRunList(c.Query("job_type"), c.Query("status"), page, size)
	response.OK(c, paged(list, total, page, size))
}

func (h *Handler) RunJob(c *gin.Context) {
	var req struct {
		JobType string `json:"job_type"`
		From    string `json:"from"`
		To      string `json:"to"`
	}
	if !h.bind(c, &req) {
		return
	}
	if h.Runner == nil {
		fail(c, apperr.Internal("后台任务未启用"))
		return
	}
	count, err := h.Runner.Replay(req.JobType, req.From, req.To)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"runs": count})
}

// ---------- 告警接入 ----------

func (h *Handler) ListWebhookTokens(c *gin.Context) {
	response.OK(c, h.Q.ListWebhookTokens())
}

func (h *Handler) GenerateWebhookToken(c *gin.Context) {
	var req struct {
		ProjectID string `json:"project_id"`
		EnvCode   string `json:"env_code"`
	}
	if !h.bind(c, &req) {
		return
	}
	token, err := h.S.Webhook.GenerateToken(h.user(c), parseUint(req.ProjectID), req.EnvCode)
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"token": token})
}

func (h *Handler) RevokeWebhookToken(c *gin.Context) {
	if err := h.S.Webhook.RevokeToken(h.user(c), pathID(c, "id")); err != nil {
		fail(c, err)
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handler) WebhookLogs(c *gin.Context) {
	page, size := pageParams(c)
	list, total := h.Q.WebhookLogs(page, size, c.Query("result"))
	response.OK(c, paged(list, total, page, size))
}

// SimulateWebhook 管理员模拟推送，便于在页面内验证接入与建单效果。
func (h *Handler) SimulateWebhook(c *gin.Context) {
	var req struct {
		ProjectID string `json:"project_id"`
		EnvCode   string `json:"env_code"`
		Payload   string `json:"payload"`
	}
	if !h.bind(c, &req) {
		return
	}
	res, err := h.S.Webhook.TestIngest(h.user(c), parseUint(req.ProjectID), req.EnvCode, []byte(req.Payload))
	if err != nil {
		fail(c, err)
		return
	}
	response.OK(c, res)
}

func (h *Handler) IngestAlerts(c *gin.Context) {
	token := c.GetHeader("X-Ops-Token")
	if token == "" {
		token = c.Query("token")
	}
	// 先限制请求体大小再读取，避免超大 payload 全量读入内存
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	raw, err := c.GetRawData()
	if err != nil {
		whLog.WithFields(logger.Fields{
			"request_id": c.GetString("request_id"),
			"ip":         c.ClientIP(),
		}).Warnf("读取告警请求体失败: %v", err)
		fail(c, apperr.New(413, 40005, "请求体过大"))
		return
	}
	res, err := h.S.Webhook.Ingest(token, raw)
	if err != nil {
		// 失败原因（Token 无效/签名错误/报文不合法）不会返回给调用方，必须落日志
		whLog.WithFields(logger.Fields{
			"request_id": c.GetString("request_id"),
			"ip":         c.ClientIP(),
			"bytes":      len(raw),
		}).Warnf("告警接入失败: %v", err)
		fail(c, err)
		return
	}
	response.OK(c, res)
}

// ---------- 审计 ----------

func (h *Handler) ListAudit(c *gin.Context) {
	page, size := pageParams(c)
	q := dto.AuditQuery{
		OperatorName: firstNonEmpty(c.Query("operator"), c.Query("operator_name")),
		Action:       c.Query("action"),
		ObjectType:   c.Query("object_type"),
		DateFrom:     firstNonEmpty(c.Query("start"), c.Query("date_from")),
		DateTo:       firstNonEmpty(c.Query("end"), c.Query("date_to")),
		Keyword:      c.Query("keyword"),
		Page:         page,
		Size:         size,
	}
	list, total, today := h.Q.ListAudit(q)
	body := paged(list, total, page, size)
	body["today_total"] = today
	response.OK(c, body)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
