package router

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ops-server/internal/config"
	"ops-server/internal/handler"
	"ops-server/internal/middleware"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/service"
	"ops-server/internal/version"
)

var checkinLog = logger.For("ops-server/router")

func New(cfg *config.Config, h *handler.Handler, authSvc *service.AuthService) *gin.Engine {
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// AccessLog 需排在 Recovery 之前：panic 由 Recovery 兜底写出 500 后，
	// 访问日志才能拿到最终状态码与耗时。
	r.Use(middleware.RequestID(), middleware.Language(), middleware.AccessLog(), middleware.Recovery(), middleware.CORS(cfg.CORSOrigin))

	api := r.Group("/api/v1")
	api.GET("/health", func(c *gin.Context) {
		// 连接池状态：open=已建立连接数，in_use=使用中，wait=等待获取连接的次数（持续增长说明池不够用）
		stats := h.S.Repo.DB.Stats()
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{
			"status":  "up",
			"version": version.Version,
			"db_pool": gin.H{
				"open":         stats.OpenConnections,
				"in_use":       stats.InUse,
				"idle":         stats.Idle,
				"max_open":     stats.MaxOpenConnections,
				"wait_count":   stats.WaitCount,
				"wait_seconds": int64(stats.WaitDuration.Seconds()),
			},
		}})
	})
	api.POST("/auth/login", middleware.RateLimit(20, time.Minute), h.Login)
	api.POST("/webhooks/alerts", middleware.RateLimit(120, time.Minute), h.IngestAlerts)

	auth := api.Group("")
	auth.Use(middleware.Auth(authSvc))
	// 自动签到：任一已登录请求触发当天在班班次补签（异步、幂等、进程内去重）。
	// 只读轮询接口（/overview，含角标计数与顶栏签到状态）为 60s 轮询，
	// 仅挂机不操作时不计入签到；登出不计数（手动签到走 POST /schedule/checkin）。
	auth.Use(func(c *gin.Context) {
		path := c.FullPath()
		polling := c.Request.Method == "GET" && path == "/api/v1/overview"
		if p := middleware.Principal(c); p.UserID > 0 && !polling && path != "/api/v1/auth/logout" {
			// 子 goroutine 不受 gin Recovery 保护，panic 会拖垮整个进程，必须单独兜底
			go func() {
				defer func() {
					if rec := recover(); rec != nil {
						checkinLog.Errorf("[auto-checkin] panic: %v\n%s", rec, string(debug.Stack()))
					}
				}()
				h.S.Sched.AutoCheckin(p.UserID)
			}()
		}
		c.Next()
	})
	{
		auth.POST("/auth/logout", h.Logout)
		auth.GET("/auth/me", h.Me)
		auth.PUT("/auth/me/profile", h.UpdateProfile)
		auth.PUT("/auth/me/password", h.ChangePassword)

		auth.GET("/dashboard", h.Dashboard)
		auth.GET("/overview", h.Overview)
		auth.GET("/meta/options", h.MetaOptions)

		// 排班
		auth.GET("/schedule/calendar", h.ScheduleCalendar)
		auth.GET("/schedule/cell", h.ScheduleCell)
		auth.GET("/schedule/history", h.ScheduleHistory)
		auth.POST("/schedule/rebuild", middleware.RequireManager(), h.RebuildSchedule)
		auth.POST("/schedule/checkin", h.CheckinToday)
		auth.POST("/schedule/adjustments", middleware.RequireManager(), h.AdjustDuty)
		auth.GET("/schedule/adjustments", h.ListAdjustments)
		auth.GET("/schedule/plans", h.ListPlans)
		auth.POST("/schedule/plans", middleware.RequireManager(), h.SavePlan)
		auth.PUT("/schedule/plans/:id", middleware.RequireManager(), h.SavePlan)
		auth.PATCH("/schedule/plans/:id/status", middleware.RequireManager(), h.PlanStatus)
		auth.DELETE("/schedule/plans/:id", middleware.RequireManager(), h.DeletePlan)
		auth.GET("/schedule/holidays", h.ListHolidays)
		auth.POST("/schedule/holidays", middleware.RequireManager(), h.SaveHoliday)
		auth.PUT("/schedule/holidays/:id", middleware.RequireManager(), h.SaveHoliday)
		auth.DELETE("/schedule/holidays/:id", middleware.RequireManager(), h.DeleteHoliday)

		// 请假与审批
		auth.GET("/leaves", h.ListLeaves)
		auth.POST("/leaves", h.CreateLeave)
		auth.POST("/leaves/:id/withdraw", h.WithdrawLeave)
		auth.POST("/leaves/:id/revoke", h.RevokeLeave)
		auth.POST("/leaves/:id/approve", middleware.RequireManager(), h.ApproveLeave)
		auth.POST("/leaves/:id/reject", middleware.RequireManager(), h.RejectLeave)
		auth.GET("/approvals/leaves", h.PendingLeaves)
		auth.GET("/approvals/records", h.ApprovalRecords)

		// 巡检模板
		auth.GET("/templates", h.ListTemplates)
		auth.POST("/templates", middleware.RequireManager(), h.SaveTemplate)
		auth.PUT("/templates/:id", middleware.RequireManager(), h.SaveTemplate)
		auth.PATCH("/templates/:id/status", middleware.RequireManager(), h.TemplateStatus)
		auth.DELETE("/templates/:id", middleware.RequireManager(), h.DeleteTemplate)

		// 任务
		auth.GET("/tasks", h.ListTasks)
		auth.GET("/tasks/stats", h.TaskStats)
		auth.POST("/tasks/plan", h.CreatePlanTask)
		auth.POST("/tasks/generate", middleware.RequireManager(), h.GenerateTasks)

		// 周期计划任务模板
		auth.GET("/tasks/plan-templates", h.ListPlanTemplates)
		auth.GET("/tasks/plan-templates/:id/instances", h.PlanTemplateInstances)
		auth.POST("/tasks/plan-templates", middleware.RequireManager(), h.SavePlanTemplate)
		auth.PUT("/tasks/plan-templates/:id", middleware.RequireManager(), h.SavePlanTemplate)
		auth.PATCH("/tasks/plan-templates/:id/status", middleware.RequireManager(), h.PlanTemplateStatus)
		auth.DELETE("/tasks/plan-templates/:id", middleware.RequireManager(), h.DeletePlanTemplate)

		auth.GET("/tasks/:id", h.TaskDetail)
		auth.GET("/tasks/:id/knowledge", h.TaskKnowledge)
		auth.PATCH("/tasks/:id/items/:itemId", h.UpdateTaskItem)
		auth.PATCH("/tasks/:id/items/:itemId/reset", h.ResetTaskItem)
		auth.POST("/tasks/:id/items/:itemId/incident", h.CreateTaskIncident)
		auth.DELETE("/tasks/:id/items/:itemId/incident", h.UnlinkTaskIncident)
		auth.POST("/tasks/:id/complete", h.CompleteTask)
		auth.POST("/tasks/:id/operation-result", h.CompleteOperationTask)
		auth.POST("/tasks/:id/cancel", h.CancelTask)
		auth.POST("/tasks/:id/handover", h.HandoverTask)

		// 故障
		auth.GET("/incidents", h.ListIncidents)
		auth.POST("/incidents", h.CreateIncident)
		auth.GET("/incidents/:id", h.IncidentDetail)
		auth.POST("/incidents/:id/notes", h.AddIncidentNote)
		auth.POST("/incidents/:id/close", h.CloseIncident)
		auth.POST("/incidents/:id/reopen", middleware.RequireManager(), h.ReopenIncident)
		auth.POST("/incidents/:id/attribution", middleware.RequireManager(), h.ReviseAttribution)
		auth.POST("/incidents/:id/handover", h.HandoverIncident)
		auth.POST("/incidents/:id/improvements", h.IncidentImprovement)

		// 改进计划
		auth.GET("/improvements", h.ListImprovements)
		auth.POST("/improvements", h.CreateImprovement)
		auth.GET("/improvements/:id", h.ImprovementDetail)
		auth.PUT("/improvements/:id", h.UpdateImprovement)
		auth.POST("/improvements/:id/approve", middleware.RequireManager(), h.ApproveImprovement)
		auth.POST("/improvements/:id/reject", middleware.RequireManager(), h.RejectImprovement)
		auth.POST("/improvements/:id/logs", h.AddImprovementLog)

		// 知识库
		auth.GET("/kb/articles", h.ListKnowledge)
		auth.POST("/kb/articles", h.SaveKnowledge)
		auth.GET("/kb/articles/:id", h.KnowledgeDetail)
		auth.PUT("/kb/articles/:id", h.SaveKnowledge)
		auth.DELETE("/kb/articles/:id", middleware.RequireManager(), h.DeleteKnowledge)
		auth.POST("/kb/articles/:id/publish", h.PublishKnowledge)
		auth.POST("/kb/articles/:id/restore", h.RestoreKnowledge)
		auth.GET("/kb/recommend", h.RecommendKnowledge)

		// 项目
		auth.GET("/projects", h.ListProjects)
		auth.GET("/projects/:id", h.ProjectDetail)
		auth.POST("/projects", middleware.RequireManager(), h.SaveProject)
		auth.PUT("/projects/:id", middleware.RequireManager(), h.SaveProject)

		// 分析
		auth.GET("/analytics/attribution", h.Attribution)
		auth.POST("/analytics/reports/query", h.ReportQuery)
		auth.GET("/analytics/reports/trend", h.ReportTrend)
		auth.GET("/analytics/kpi", h.KPI)
		auth.GET("/analytics/kpi/trend", h.KPITrend)
		auth.GET("/analytics/kpi/:userId", h.KPIDetail)
		auth.GET("/analytics/stat/meta", h.StatMeta)
		auth.GET("/analytics/stat/dirty-ranges", h.StatDirtyRanges)
		auth.GET("/analytics/jobs", h.ListJobs)
		auth.GET("/analytics/jobs/latest", h.LatestJobs)
		auth.GET("/analytics/jobs/attempts", h.JobAttempts)
		auth.POST("/analytics/stat/recalc", h.StatRecalc)
		auth.POST("/analytics/jobs/run", h.RunJob)

		// 审计
		auth.GET("/audit/logs", middleware.RequireManager(), h.ListAudit)

		// 告警接入：所有登录用户均可完整管理，保留 /admin/webhook 路径以兼容现有接口调用。
		auth.GET("/admin/webhook/tokens", h.ListWebhookTokens)
		auth.POST("/admin/webhook/tokens", h.GenerateWebhookToken)
		auth.DELETE("/admin/webhook/tokens/:id", h.RevokeWebhookToken)
		auth.GET("/admin/webhook/logs", h.WebhookLogs)
		auth.POST("/admin/webhook/simulate", h.SimulateWebhook)

		// 管理
		admin := auth.Group("/admin", middleware.RequireAdmin())
		{
			admin.GET("/users", h.ListUsers)
			admin.POST("/users", h.CreateUser)
			admin.PUT("/users/:id", h.UpdateUser)
			admin.PATCH("/users/:id/status", h.UserStatus)
			admin.POST("/users/:id/reset-password", h.ResetUserPassword)
			admin.GET("/teams", h.ListTeams)
			admin.POST("/teams", h.SaveTeam)
			admin.PUT("/teams/:id", h.SaveTeam)
			admin.DELETE("/teams/:id", h.DeleteTeam)
			admin.GET("/shifts", h.ListShifts)
			admin.POST("/shifts", h.SaveShift)
			admin.PUT("/shifts/:id", h.SaveShift)
			admin.DELETE("/shifts/:id", h.DeleteShift)
			admin.GET("/dicts", h.ListDicts)
			admin.POST("/dicts", h.SaveDict)
			admin.PUT("/dicts/:id", h.SaveDict)
			admin.DELETE("/dicts/:id", h.DeleteDict)
			admin.GET("/sla", h.ListSLA)
			admin.PUT("/sla", h.UpdateSLA)
			admin.GET("/handover/preview", h.PreviewHandover)
			admin.GET("/handover", h.ListHandovers)
			admin.POST("/handover", h.ExecuteHandover)
		}
		auth.GET("/kpi/weights", h.GetWeights)
		auth.PUT("/kpi/weights", middleware.RequireManager(), h.UpdateWeights)
	}

	// 前端静态资源（可选）：构建后由后端直接托管
	dist := filepath.Join("..", "web", "dist")
	if _, err := os.Stat(dist); err == nil {
		r.Static("/assets", filepath.Join(dist, "assets"))
		r.StaticFile("/favicon.ico", filepath.Join(dist, "favicon.ico"))
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"code": 40401, "message": "接口不存在"})
				return
			}
			// 入口页禁用缓存：发版后浏览器必须拉取新 index.html，避免加载旧 JS 产物
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.File(filepath.Join(dist, "index.html"))
		})
	} else {
		r.NoRoute(func(c *gin.Context) {
			c.JSON(http.StatusNotFound, gin.H{"code": 40401, "message": "资源不存在"})
		})
	}
	return r
}
