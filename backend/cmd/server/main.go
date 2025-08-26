package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"phd-job-platform/internal/infrastructure/config"
	"phd-job-platform/internal/infrastructure/database/migrations"
	"phd-job-platform/internal/infrastructure/logger"
	"phd-job-platform/internal/interfaces/http/router"

	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// 加载配置
	cfg := config.Load()

	// 初始化日志
	appLogger := logger.New(cfg.Log.Level, cfg.Log.Format)
	appLogger.Info("Starting PhD Job Platform API Server...",
		"env", cfg.App.Env,
		"port", cfg.App.Port)

	// 初始化数据库
	dbManager, err := config.NewDatabaseManager(&cfg.Database)
	if err != nil {
		appLogger.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer dbManager.Close()

	appLogger.Info("Database connected successfully", "type", cfg.Database.Type)

	// 执行数据库迁移
	migrator := migrations.NewMigrator(dbManager, appLogger)
	if err := migrator.Migrate(); err != nil {
		appLogger.Error("Failed to migrate database", "error", err)
		os.Exit(1)
	}

	if err := migrator.CreateIndexes(); err != nil {
		appLogger.Error("Failed to create indexes", "error", err)
		os.Exit(1)
	}

	if err := migrator.SeedData(); err != nil {
		appLogger.Error("Failed to seed data", "error", err)
		os.Exit(1)
	}

	// 创建路由器
	r := router.New(cfg, appLogger, dbManager)
	r.Setup()

	// 启动服务器
	go func() {
		addr := fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
		appLogger.Info("Server listening on", "address", addr)

		if err := r.App().Listen(addr); err != nil {
			appLogger.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	if err := r.App().Shutdown(); err != nil {
		appLogger.Error("Server forced to shutdown", "error", err)
	}

	appLogger.Info("Server exited")
}
