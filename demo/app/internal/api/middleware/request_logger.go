package middleware

import (
	"log/slog"
	"time"

	"demoapp/internal/logging"

	"github.com/gin-gonic/gin"
)

// RequestLogger 在请求结束后记录一条简洁日志。
// 这条日志的目的不是替代专业日志系统，而是让课堂上能直接看到：
// 一次请求什么时候进来、返回什么状态码、对应哪个 trace。
func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		ctx := c.Request.Context()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		logger.InfoContext(
			ctx,
			"http request completed",
			"layer", "api",
			"trace_id", logging.TraceIDFromContext(ctx),
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}
