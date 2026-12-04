package middleware

import (
	"github.com/gin-gonic/gin"

	"ops-server/internal/pkg/i18n"
)

// Language 解析请求语言（X-Language 优先，其次 Accept-Language）并存入上下文，
// 供响应层统一翻译面向用户的错误信息。
func Language() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("lang", i18n.Detect(c.GetHeader("X-Language"), c.GetHeader("Accept-Language")))
		c.Next()
	}
}
