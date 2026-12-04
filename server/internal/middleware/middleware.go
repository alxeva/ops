package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"

	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/pkg/response"
	"ops-server/internal/service"
)

const ctxPrincipal = "principal"

var (
	recLog  = logger.For("ops-server/middleware")
	authLog = logger.For("ops-server/middleware/auth")
)

// RequestID 为每个请求生成追踪号，并回写响应头。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" {
			buf := make([]byte, 8)
			_, _ = rand.Read(buf)
			id = "req_" + hex.EncodeToString(buf)
		}
		c.Set("request_id", id)
		c.Header("X-Request-Id", id)
		c.Next()
	}
}

// Recovery 捕获 panic，统一返回 500。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				recLog.Errorf("[panic] %v\n%s", r, string(debug.Stack()))
				response.Fail(c, apperr.Internal("服务内部错误"))
			}
		}()
		c.Next()
	}
}

// CORS 允许前端跨域携带凭证。
func CORS(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allow := origin
		if allow == "" || allow == "*" {
			allow = "*"
		}
		c.Header("Access-Control-Allow-Origin", allow)
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Language,X-Ops-Token,X-Request-Id")
		c.Header("Access-Control-Expose-Headers", "X-Request-Id")
		if allow != "*" {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// Auth 校验 JWT + 会话，注入当前操作人。
func Auth(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		p, err := authSvc.Authenticate(token)
		if err != nil {
			authLog.WithFields(logger.Fields{
				"request_id": requestIDOf(c),
				"path":       c.Request.URL.Path,
				"ip":         c.ClientIP(),
			}).Warnf("认证失败: %v", err)
			response.Fail(c, err)
			return
		}
		c.Set(ctxPrincipal, p)
		c.Next()
	}
}

func bearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	return ""
}

// Principal 读取当前操作人。
func Principal(c *gin.Context) principal.Principal {
	if v, ok := c.Get(ctxPrincipal); ok {
		if p, ok := v.(principal.Principal); ok {
			return p
		}
	}
	return principal.Principal{}
}

// RequireManager 仅主管与管理员。
func RequireManager() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Principal(c)
		if !p.IsManager() {
			denyLog(c, p, "主管")
			response.Fail(c, apperr.Forbidden("当前角色无权访问该功能"))
			return
		}
		c.Next()
	}
}

// RequireAdmin 仅管理员。
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Principal(c)
		if !p.IsAdmin() {
			denyLog(c, p, "管理员")
			response.Fail(c, apperr.Forbidden("仅管理员可执行该操作"))
			return
		}
		c.Next()
	}
}

// denyLog 记录越权访问，便于审计异常调用与前端入口配置错误。
func denyLog(c *gin.Context, p principal.Principal, require string) {
	authLog.WithFields(logger.Fields{
		"request_id": requestIDOf(c),
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
		"user_id":    p.UserID,
		"role":       p.Role,
		"ip":         c.ClientIP(),
	}).Warnf("拒绝访问：需要%s角色", require)
}
