package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"ops-server/internal/middleware"
	"ops-server/internal/pkg/apperr"
	"ops-server/internal/pkg/logger"
	"ops-server/internal/pkg/principal"
	"ops-server/internal/pkg/response"
	"ops-server/internal/query"
	"ops-server/internal/scheduler"
	"ops-server/internal/service"
)

var hlog = logger.For("ops-server/handler")

type Handler struct {
	S      *service.Services
	Q      *query.Queries
	Runner *scheduler.Runner
}

func New(s *service.Services, q *query.Queries) *Handler { return &Handler{S: s, Q: q} }

func (h *Handler) user(c *gin.Context) principal.Principal { return middleware.Principal(c) }

func (h *Handler) bind(c *gin.Context, out interface{}) bool {
	if err := c.ShouldBindJSON(out); err != nil {
		// 访问日志已记录 400，这里补充解析失败的具体原因，仅在 debug 级别输出
		hlog.WithFields(logger.Fields{
			"request_id": c.GetString("request_id"),
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
		}).Debugf("请求参数解析失败: %v", err)
		fail(c, apperr.BadRequest("请求参数格式不正确"))
		return false
	}
	return true
}

func pathID(c *gin.Context, name string) uint64 {
	v, _ := strconv.ParseUint(c.Param(name), 10, 64)
	return v
}

func queryID(c *gin.Context, name string) uint64 {
	v, _ := strconv.ParseUint(c.Query(name), 10, 64)
	return v
}

func queryInt(c *gin.Context, name string, def int) int {
	raw := c.Query(name)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

// pageParams 归一化分页参数。
func pageParams(c *gin.Context) (int, int) {
	page := queryInt(c, "page", 1)
	size := queryInt(c, "size", 20)
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 200 {
		size = 200
	}
	return page, size
}

func paged(list interface{}, total int64, page, size int) gin.H {
	return gin.H{"list": list, "total": total, "page": page, "size": size}
}

func fail(c *gin.Context, err error) {
	response.Fail(c, err)
}

func boolQuery(c *gin.Context, name string) bool {
	v := strings.ToLower(c.Query(name))
	return v == "1" || v == "true" || v == "yes"
}

// queryCSV 解析逗号分隔的查询参数（忽略空白项）。
func queryCSV(c *gin.Context, name string) []string {
	raw := c.Query(name)
	if raw == "" {
		return nil
	}
	out := make([]string, 0, 4)
	for _, it := range strings.Split(raw, ",") {
		if it = strings.TrimSpace(it); it != "" {
			out = append(out, it)
		}
	}
	return out
}
