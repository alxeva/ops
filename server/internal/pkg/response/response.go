package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/i18n"
	"ops-server/internal/pkg/logger"
)

var respLog = logger.For("ops-server/pkg/response")

type Body struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Details   interface{} `json:"details,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}

func requestID(c *gin.Context) string {
	if v, ok := c.Get("request_id"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return c.GetHeader("X-Request-Id")
}

// OK 成功响应。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "ok", Data: data, RequestID: requestID(c)})
}

// Fail 失败响应，自动区分业务错误与未知错误。
// 5xx 会记录原始错误：apperr.As 对未知错误只返回通用文案，不落日志会丢失根因。
func Fail(c *gin.Context, err error) {
	ae := apperr.As(err)
	if ae.HTTP >= http.StatusInternalServerError {
		respLog.WithFields(logger.Fields{
			"request_id": requestID(c),
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     ae.HTTP,
			"code":       ae.Code,
		}).Errorf("请求处理失败: %v", err)
	}
	lang := c.GetString("lang")
	if lang == "" {
		lang = i18n.ZhCN
	}
	c.AbortWithStatusJSON(ae.HTTP, Body{
		Code:      ae.Code,
		Message:   i18n.T(lang, ae.Message),
		Details:   ae.Details,
		RequestID: requestID(c),
	})
}
