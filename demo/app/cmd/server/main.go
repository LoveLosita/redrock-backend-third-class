package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"demoapp/internal/api/handler"
	"demoapp/internal/api/middleware"
	"demoapp/internal/config"
	"demoapp/internal/dao"
	"demoapp/internal/logging"
	"demoapp/internal/service"
	"demoapp/internal/telemetry"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	if err := run(); err != nil {
		// 这里保留标准库兜底输出，避免 logger 初始化失败时彻底静默。
		fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	logger := logging.NewLogger()

	// Gin 是教学 demo 里最直观的 HTTP 框架，这里仍然通过配置控制模式，
	// 让学生看到“环境不同，运行模式也可能不同”。
	gin.SetMode(cfg.GinMode)

	rootCtx := context.Background()

	// OpenTelemetry 需要尽早初始化，这样后面的 HTTP 请求和自定义 span
	// 才能挂到同一个 tracer provider 上。
	shutdownTelemetry, err := telemetry.NewTracerProvider(rootCtx, cfg)
	if err != nil {
		return fmt.Errorf("initialize telemetry: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := shutdownTelemetry(shutdownCtx); shutdownErr != nil {
			logger.Error("shutdown telemetry failed", "error", shutdownErr)
		}
	}()

	db, err := dao.NewDB(cfg, logger)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("unwrap sql db: %w", err)
	}
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			logger.Error("close database failed", "error", closeErr)
		}
	}()

	// mysql/init.sql 已经负责初始化表结构，这里再做一次 AutoMigrate，
	// 是为了课堂演示更稳定：即使初始化脚本被改动，服务启动时也能自我修复。
	if err := dao.AutoMigrate(rootCtx, db, logger); err != nil {
		return fmt.Errorf("auto migrate schema: %w", err)
	}

	userDAO := dao.NewUserDAO(db, logger)
	userService := service.NewUserService(userDAO, logger)

	router := gin.New()
	router.Use(gin.Recovery())

	// otelgin 会为每个进入 Gin 的请求生成基础 span。
	// 后面的 service 和 dao 层再在此基础上补充子 span。
	router.Use(otelgin.Middleware(cfg.OTELServiceName))
	router.Use(middleware.RequestLogger(logger))

	apiGroup := router.Group("/api")

	healthHandler := handler.NewHealthHandler(sqlDB)
	healthHandler.Register(apiGroup)

	userHandler := handler.NewUserHandler(userService, logger)
	userHandler.Register(apiGroup)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-stopCtx.Done()

		logger.Info("shutdown signal received", "reason", stopCtx.Err())

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}()

	logger.Info(
		"server is starting",
		"layer", "bootstrap",
		"app_env", cfg.AppEnv,
		"app_port", cfg.AppPort,
		"mysql_host", cfg.MySQLHost,
		"mysql_port", cfg.MySQLPort,
		"otel_endpoint", cfg.OTELExporterOTLPEndpoint,
	)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen and serve: %w", err)
	}

	logger.Info("server stopped")
	return nil
}
