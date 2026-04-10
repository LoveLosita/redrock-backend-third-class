package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"demoapp/internal/logging"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type HealthHandler struct {
	db *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Register(group *gin.RouterGroup) {
	group.GET("/health", h.Check)
}

// Check 同时检查服务进程和数据库连通性。
// 这样学生可以看到：健康检查不是“程序跑着就算健康”，外部依赖是否可用也很重要。
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, span := otel.Tracer("demoapp/api/health").Start(c.Request.Context(), "api.health.check")
	defer span.End()

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := h.db.PingContext(pingCtx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "database ping failed")

		c.JSON(http.StatusServiceUnavailable, gin.H{
			"message":  "service is unhealthy",
			"database": "down",
			"trace_id": logging.TraceIDFromContext(ctx),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "service is healthy",
		"database": "up",
		"trace_id": logging.TraceIDFromContext(ctx),
	})
}
