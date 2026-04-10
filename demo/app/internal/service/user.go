package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"demoapp/internal/dao"
	"demoapp/internal/logging"
	"demoapp/internal/model"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type CreateUserInput struct {
	Name  string
	Email string
}

type UpdateUserInput struct {
	Name  string
	Email string
}

// UserService 承接“业务流程”这层职责。
// 对课堂来说，这一层最值得讲的点是：
// 它不直接处理 HTTP，也不直接写数据库，而是组织业务动作。
type UserService struct {
	userDAO *dao.UserDAO
	logger  *slog.Logger
	tracer  trace.Tracer
}

func NewUserService(userDAO *dao.UserDAO, logger *slog.Logger) *UserService {
	return &UserService{
		userDAO: userDAO,
		logger:  logger,
		tracer:  otel.Tracer("demoapp/service/user"),
	}
}

func (s *UserService) CreateUser(ctx context.Context, input CreateUserInput) (*model.User, error) {
	ctx, span := s.tracer.Start(ctx, "service.user.create")
	defer span.End()

	input.Name, input.Email = normalizeUserInput(input.Name, input.Email)
	span.SetAttributes(attribute.String("user.email", input.Email))

	existingUser, err := s.userDAO.GetByEmail(ctx, input.Email)
	if err == nil && existingUser != nil {
		span.RecordError(ErrEmailAlreadyExists)
		span.SetStatus(codes.Error, "email already exists")
		return nil, ErrEmailAlreadyExists
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		span.RecordError(err)
		span.SetStatus(codes.Error, "check duplicate email failed")
		return nil, err
	}

	user := &model.User{
		Name:  input.Name,
		Email: input.Email,
	}

	if err := s.userDAO.Create(ctx, user); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "create user failed")
		return nil, err
	}

	s.logger.InfoContext(
		ctx,
		"user creation flow completed",
		"layer", "service",
		"trace_id", logging.TraceIDFromContext(ctx),
		"user_id", user.ID,
	)

	return user, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]model.User, error) {
	ctx, span := s.tracer.Start(ctx, "service.user.list")
	defer span.End()

	users, err := s.userDAO.List(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "list users failed")
		return nil, err
	}

	return users, nil
}

func (s *UserService) GetUserByID(ctx context.Context, id uint64) (*model.User, error) {
	ctx, span := s.tracer.Start(
		ctx,
		"service.user.get_by_id",
		trace.WithAttributes(attribute.Int64("user.id", int64(id))),
	)
	defer span.End()

	user, err := s.userDAO.GetByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		span.RecordError(ErrUserNotFound)
		span.SetStatus(codes.Error, "user not found")
		return nil, ErrUserNotFound
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "get user by id failed")
		return nil, err
	}

	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id uint64, input UpdateUserInput) (*model.User, error) {
	ctx, span := s.tracer.Start(
		ctx,
		"service.user.update",
		trace.WithAttributes(attribute.Int64("user.id", int64(id))),
	)
	defer span.End()

	input.Name, input.Email = normalizeUserInput(input.Name, input.Email)

	user, err := s.userDAO.GetByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		span.RecordError(ErrUserNotFound)
		span.SetStatus(codes.Error, "user not found")
		return nil, ErrUserNotFound
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "load user before update failed")
		return nil, err
	}

	if user.Email != input.Email {
		existingUser, err := s.userDAO.GetByEmail(ctx, input.Email)
		if err == nil && existingUser != nil {
			span.RecordError(ErrEmailAlreadyExists)
			span.SetStatus(codes.Error, "email already exists")
			return nil, ErrEmailAlreadyExists
		}

		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			span.RecordError(err)
			span.SetStatus(codes.Error, "check duplicate email before update failed")
			return nil, err
		}
	}

	user.Name = input.Name
	user.Email = input.Email

	if err := s.userDAO.Update(ctx, user); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "update user failed")
		return nil, err
	}

	return user, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id uint64) error {
	ctx, span := s.tracer.Start(
		ctx,
		"service.user.delete",
		trace.WithAttributes(attribute.Int64("user.id", int64(id))),
	)
	defer span.End()

	if _, err := s.userDAO.GetByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		span.RecordError(ErrUserNotFound)
		span.SetStatus(codes.Error, "user not found")
		return ErrUserNotFound
	} else if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "load user before delete failed")
		return err
	}

	if err := s.userDAO.Delete(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		span.RecordError(ErrUserNotFound)
		span.SetStatus(codes.Error, "user not found")
		return ErrUserNotFound
	} else if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "delete user failed")
		return err
	}

	return nil
}

func normalizeUserInput(name, email string) (string, string) {
	return strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email))
}
