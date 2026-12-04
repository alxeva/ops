package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ops-server/internal/pkg/logger"
)

var accessLog = logger.For("ops-server/middleware/accesslog")

// slowRequest 超过该耗时的成功请求按 WARN 记录，便于发现性能退化。
const slowRequest = time.Second

// AccessLog 输出 HTTP 访问日志：方法、路径、状态码、耗时、来源 IP、请求号与操作人。
// 5xx 记 ERROR，4xx 慢请求记 WARN，其余记 INFO；健康检查与静态资源不记录，
// 避免前端轮询和页面资源加载淹没业务日志。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		if skipAccess(c) {
			c.Next()
			return
		}
		start := time.Now()
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method, path := c.Request.Method, c.Request.URL.Path
		log := accessLog.WithFields(logger.Fields{
			"request_id": requestIDOf(c),
			"method":     method,
			"path":       path,
			"status":     status,
			"latency_ms": latency.Milliseconds(),
			"ip":         c.ClientIP(),
			"size":       c.Writer.Size(),
		})
		if p := Principal(c); p.UserID > 0 {
			log = log.WithFields(logger.Fields{"user_id": p.UserID, "role": p.Role})
		}

		const format = "[access] %s %s -> %d (%s)"
		switch {
		case status >= http.StatusInternalServerError:
			log.Errorf(format, method, path, status, latency)
		case status >= http.StatusBadRequest || latency >= slowRequest:
			log.Warnf(format, method, path, status, latency)
		default:
			log.Infof(format, method, path, status, latency)
		}
	}
}

// skipAccess 跳过非 API 请求（静态资源、SPA 页面）与预检请求。
// 接口未命中路由时 FullPath 为空，仍按原始路径判断，保证 404 也能被记录。
func skipAccess(c *gin.Context) bool {
	if c.Request.Method == http.MethodOptions {
		return true
	}
	path := c.Request.URL.Path
	if path == "/api/v1/health" || path == "/favicon.ico" || strings.HasPrefix(path, "/assets/") {
		return true
	}
	return !strings.HasPrefix(path, "/api/")
}

// requestIDOf 读取 RequestID 中间件写入的追踪号，回退到请求头。
func requestIDOf(c *gin.Context) string {
	if v := c.GetString("request_id"); v != "" {
		return v
	}
	return c.GetHeader("X-Request-Id")
}
