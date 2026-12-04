package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"ops-server/internal/pkg/logger"
)

var rateLog = logger.For("ops-server/middleware/ratelimit")

type rateEntry struct {
	windowStart time.Time
	count       int
}

// RateLimit 基于 ClientIP 的固定窗口限流，用于登录防爆破、告警接口防刷。
// max 为窗口内允许的最大请求数；超限返回 429。
func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	var (
		mu        sync.Mutex
		visits    = make(map[string]*rateEntry)
		lastSweep = time.Now()
	)
	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()
		mu.Lock()
		e, ok := visits[key]
		if !ok || now.Sub(e.windowStart) >= window {
			e = &rateEntry{windowStart: now}
			visits[key] = e
		}
		e.count++
		over := e.count > max
		// 惰性清理过期窗口，避免长期运行的 map 无限增长
		if now.Sub(lastSweep) >= window*4 {
			for k, v := range visits {
				if now.Sub(v.windowStart) >= window*4 {
					delete(visits, k)
				}
			}
			lastSweep = now
		}
		mu.Unlock()
		if over {
			rateLog.WithFields(logger.Fields{
				"request_id": requestIDOf(c),
				"path":       c.Request.URL.Path,
				"ip":         key,
				"limit":      max,
				"window":     window.String(),
			}).Warnf("触发限流：%d 次/%s", e.count, window)
			c.AbortWithStatusJSON(429, gin.H{"code": 42901, "message": "请求过于频繁，请稍后重试"})
			return
		}
		c.Next()
	}
}
