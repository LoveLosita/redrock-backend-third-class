package dao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"demoapp/internal/config"
	"demoapp/internal/logging"
	"demoapp/internal/model"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// UserDAO 负责和数据库打交道。
// 课堂上可以把它讲成“所有数据库相关工作尽量收口在这一层”。
type UserDAO struct {
	db     *gorm.DB
	logger *slog.Logger
	tracer trace.Tracer
}

func NewDB(cfg config.Config, logger *slog.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MySQLUser,
		cfg.MySQLPassword,
		cfg.MySQLHost,
		cfg.MySQLPort,
		cfg.MySQLDatabase,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open gorm db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}

	// 课堂 demo 的流量不大，但把连接池参数显式写出来有助于学生理解：
	// 数据库连接不是“无限开”，而是需要基本约束。
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	logger.Info(
		"database connected",
		"layer", "dao",
		"mysql_host", cfg.MySQLHost,
		"mysql_port", cfg.MySQLPort,
		"mysql_database", cfg.MySQLDatabase,
	)

	return db, nil
}

func AutoMigrate(ctx context.Context, db *gorm.DB, logger *slog.Logger) error {
	tracer := otel.Tracer("demoapp/dao")
	ctx, span := tracer.Start(ctx, "dao.db.auto_migrate")
	defer span.End()

	if err := db.WithContext(ctx).AutoMigrate(&model.User{}); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "auto migrate failed")

		logger.ErrorContext(
			ctx,
			"auto migrate failed",
			"layer", "dao",
			"trace_id", logging.TraceIDFromContext(ctx),
			"error", err,
		)

		return err
	}

	logger.InfoContext(
		ctx,
		"database schema is ready",
		"layer", "dao",
		"trace_id", logging.TraceIDFromContext(ctx),
	)

	return nil
}

func NewUserDAO(db *gorm.DB, logger *slog.Logger) *UserDAO {
	return &UserDAO{
		db:     db,
		logger: logger,
		tracer: otel.Tracer("demoapp/dao/user"),
	}
}

func (d *UserDAO) Create(ctx context.Context, user *model.User) error {
	ctx, span := d.tracer.Start(
		ctx,
		"dao.user.create",
		trace.WithAttributes(
			attribute.String("db.system", "mysql"),
			attribute.String("db.operation", "INSERT"),
			attribute.String("db.table", "users"),
		),
	)
	defer span.End()

	if err := d.db.WithContext(ctx).Create(user).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "insert user failed")

		d.logger.ErrorContext(
			ctx,
			"insert user failed",
			"layer", "dao",
			"trace_id", logging.TraceIDFromContext(ctx),
			"email", user.Email,
			"error", err,
		)

		return err
	}

	d.logger.InfoContext(
		ctx,
		"user inserted into database",
		"layer", "dao",
		"trace_id", logging.TraceIDFromContext(ctx),
		"user_id", user.ID,
	)

	return nil
}

func (d *UserDAO) List(ctx context.Context) ([]model.User, error) {
	ctx, span := d.tracer.Start(
		ctx,
		"dao.user.list",
		trace.WithAttributes(
			attribute.String("db.system", "mysql"),
			attribute.String("db.operation", "SELECT"),
			attribute.String("db.table", "users"),
		),
	)
	defer span.End()

	users := make([]model.User, 0)
	if err := d.db.WithContext(ctx).Order("id ASC").Find(&users).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "list users failed")

		d.logger.ErrorContext(
			ctx,
			"list users failed",
			"layer", "dao",
			"trace_id", logging.TraceIDFromContext(ctx),
			"error", err,
		)

		return nil, err
	}

	return users, nil
}

func (d *UserDAO) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	ctx, span := d.tracer.Start(
		ctx,
		"dao.user.get_by_id",
		trace.WithAttributes(
			attribute.String("db.system", "mysql"),
			attribute.String("db.operation", "SELECT"),
			attribute.String("db.table", "users"),
			attribute.Int64("user.id", int64(id)),
		),
	)
	defer span.End()

	var user model.User
	if err := d.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			d.logger.ErrorContext(
				ctx,
				"get user by id failed",
				"layer", "dao",
				"trace_id", logging.TraceIDFromContext(ctx),
				"user_id", id,
				"error", err,
			)
		}

		span.RecordError(err)
		span.SetStatus(codes.Error, "get user by id failed")
		return nil, err
	}

	return &user, nil
}

func (d *UserDAO) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	ctx, span := d.tracer.Start(
		ctx,
		"dao.user.get_by_email",
		trace.WithAttributes(
			attribute.String("db.system", "mysql"),
			attribute.String("db.operation", "SELECT"),
			attribute.String("db.table", "users"),
		),
	)
	defer span.End()

	var user model.User
	if err := d.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			d.logger.ErrorContext(
				ctx,
				"get user by email failed",
				"layer", "dao",
				"trace_id", logging.TraceIDFromContext(ctx),
				"email", email,
				"error", err,
			)
		}

		span.RecordError(err)
		span.SetStatus(codes.Error, "get user by email failed")
		return nil, err
	}

	return &user, nil
}

func (d *UserDAO) Update(ctx context.Context, user *model.User) error {
	ctx, span := d.tracer.Start(
		ctx,
		"dao.user.update",
		trace.WithAttributes(
			attribute.String("db.system", "mysql"),
			attribute.String("db.operation", "UPDATE"),
			attribute.String("db.table", "users"),
			attribute.Int64("user.id", int64(user.ID)),
		),
	)
	defer span.End()

	if err := d.db.WithContext(ctx).Save(user).Error; err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "update user failed")

		d.logger.ErrorContext(
			ctx,
			"update user failed",
			"layer", "dao",
			"trace_id", logging.TraceIDFromContext(ctx),
			"user_id", user.ID,
			"error", err,
		)

		return err
	}

	return nil
}

func (d *UserDAO) Delete(ctx context.Context, id uint64) error {
	ctx, span := d.tracer.Start(
		ctx,
		"dao.user.delete",
		trace.WithAttributes(
			attribute.String("db.system", "mysql"),
			attribute.String("db.operation", "DELETE"),
			attribute.String("db.table", "users"),
			attribute.Int64("user.id", int64(id)),
		),
	)
	defer span.End()

	result := d.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		span.RecordError(result.Error)
		span.SetStatus(codes.Error, "delete user failed")

		d.logger.ErrorContext(
			ctx,
			"delete user failed",
			"layer", "dao",
			"trace_id", logging.TraceIDFromContext(ctx),
			"user_id", id,
			"error", result.Error,
		)

		return result.Error
	}

	if result.RowsAffected == 0 {
		notFoundErr := gorm.ErrRecordNotFound
		span.RecordError(notFoundErr)
		span.SetStatus(codes.Error, "user not found")
		return notFoundErr
	}

	return nil
}
