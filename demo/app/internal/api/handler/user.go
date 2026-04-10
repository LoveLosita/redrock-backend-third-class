package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"demoapp/internal/logging"
	"demoapp/internal/service"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type UserHandler struct {
	userService *service.UserService
	logger      *slog.Logger
}

type createUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=64"`
	Email string `json:"email" binding:"required,email,max=128"`
}

type updateUserRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=64"`
	Email string `json:"email" binding:"required,email,max=128"`
}

func NewUserHandler(userService *service.UserService, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

func (h *UserHandler) Register(group *gin.RouterGroup) {
	group.POST("/users", h.CreateUser)
	group.GET("/users", h.ListUsers)
	group.GET("/users/:id", h.GetUser)
	group.PUT("/users/:id", h.UpdateUser)
	group.DELETE("/users/:id", h.DeleteUser)
}

// CreateUser 负责 HTTP 层的工作：收请求、校验输入、调用 service、返回响应。
// 这正是课堂上要强调的 api 层职责。
func (h *UserHandler) CreateUser(c *gin.Context) {
	ctx, span := otel.Tracer("demoapp/api/user").Start(c.Request.Context(), "api.user.create")
	defer span.End()

	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "bind create user request failed")

		h.logger.ErrorContext(
			ctx,
			"bind create user request failed",
			"layer", "api",
			"trace_id", logging.TraceIDFromContext(ctx),
			"error", err,
		)

		c.JSON(http.StatusBadRequest, gin.H{
			"message":  "invalid request body",
			"trace_id": logging.TraceIDFromContext(ctx),
		})
		return
	}

	user, err := h.userService.CreateUser(ctx, service.CreateUserInput{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		h.writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "user created",
		"data":     user,
		"trace_id": logging.TraceIDFromContext(ctx),
	})
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	ctx, span := otel.Tracer("demoapp/api/user").Start(c.Request.Context(), "api.user.list")
	defer span.End()

	users, err := h.userService.ListUsers(ctx)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "users fetched",
		"data":     users,
		"trace_id": logging.TraceIDFromContext(ctx),
	})
}

func (h *UserHandler) GetUser(c *gin.Context) {
	ctx, span := otel.Tracer("demoapp/api/user").Start(c.Request.Context(), "api.user.get_by_id")
	defer span.End()

	id, ok := h.parseID(c)
	if !ok {
		span.SetStatus(codes.Error, "invalid user id")
		return
	}

	user, err := h.userService.GetUserByID(ctx, id)
	if err != nil {
		h.writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "user fetched",
		"data":     user,
		"trace_id": logging.TraceIDFromContext(ctx),
	})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	ctx, span := otel.Tracer("demoapp/api/user").Start(c.Request.Context(), "api.user.update")
	defer span.End()

	id, ok := h.parseID(c)
	if !ok {
		span.SetStatus(codes.Error, "invalid user id")
		return
	}

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "bind update user request failed")

		c.JSON(http.StatusBadRequest, gin.H{
			"message":  "invalid request body",
			"trace_id": logging.TraceIDFromContext(ctx),
		})
		return
	}

	user, err := h.userService.UpdateUser(ctx, id, service.UpdateUserInput{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		h.writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "user updated",
		"data":     user,
		"trace_id": logging.TraceIDFromContext(ctx),
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	ctx, span := otel.Tracer("demoapp/api/user").Start(c.Request.Context(), "api.user.delete")
	defer span.End()

	id, ok := h.parseID(c)
	if !ok {
		span.SetStatus(codes.Error, "invalid user id")
		return
	}

	if err := h.userService.DeleteUser(ctx, id); err != nil {
		h.writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "user deleted",
		"trace_id": logging.TraceIDFromContext(ctx),
	})
}

func (h *UserHandler) parseID(c *gin.Context) (uint64, bool) {
	rawID := c.Param("id")
	id, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message":  "id must be an unsigned integer",
			"trace_id": logging.TraceIDFromContext(c.Request.Context()),
		})
		return 0, false
	}

	return id, true
}

func (h *UserHandler) writeServiceError(c *gin.Context, err error) {
	requestCtx := c.Request.Context()

	switch {
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"message":  "user not found",
			"trace_id": logging.TraceIDFromContext(requestCtx),
		})
	case errors.Is(err, service.ErrEmailAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{
			"message":  "email already exists",
			"trace_id": logging.TraceIDFromContext(requestCtx),
		})
	default:
		h.logger.ErrorContext(
			requestCtx,
			"request failed in service layer",
			"layer", "api",
			"trace_id", logging.TraceIDFromContext(requestCtx),
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"message":  "internal server error",
			"trace_id": logging.TraceIDFromContext(requestCtx),
		})
	}
}
