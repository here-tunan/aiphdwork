package router

import (
	"errors"
	"phd-job-platform/internal/application/service"
	"phd-job-platform/internal/infrastructure/auth"
	"phd-job-platform/internal/infrastructure/config"
	"phd-job-platform/internal/infrastructure/database/repository"
	"phd-job-platform/internal/infrastructure/logger"
	"phd-job-platform/internal/interfaces/http/controller"
	"phd-job-platform/internal/interfaces/http/middleware"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Router handles HTTP routing and dependency injection
type Router struct {
	app       *fiber.App
	config    *config.Config
	logger    *logger.Logger
	dbManager *config.DatabaseManager
	
	// Services
	authService     *service.AuthService
	jwtService      *auth.JWTService
	passwordService *auth.PasswordService
	
	// Controllers
	authController *controller.AuthController
}

// New creates a new router with dependency injection
func New(cfg *config.Config, log *logger.Logger, dbManager *config.DatabaseManager) *Router {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			// Custom error handling
			code := fiber.StatusInternalServerError
			var e *fiber.Error
			if errors.As(err, &e) {
				code = e.Code
			}

			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"message": "Request failed",
				"error": fiber.Map{
					"code":    "SERVER_ERROR",
					"message": err.Error(),
				},
			})
		},
	})

	// Initialize services
	passwordService := auth.NewPasswordService()
	jwtService := auth.NewJWTService(&auth.JWTConfig{
		Secret:     cfg.JWT.Secret,
		Issuer:     "phd-job-platform",
		ExpireTime: cfg.JWT.ExpiresIn,
	})
	
	// Initialize repositories
	userRepo := repository.NewUserRepository(dbManager.Engine())
	
	// Initialize application services
	authService := service.NewAuthService(userRepo, passwordService, jwtService)
	
	// Initialize controllers
	authController := controller.NewAuthController(authService)

	return &Router{
		app:             app,
		config:          cfg,
		logger:          log,
		dbManager:       dbManager,
		authService:     authService,
		jwtService:      jwtService,
		passwordService: passwordService,
		authController:  authController,
	}
}

// Setup 设置路由和中间件
func (r *Router) Setup() {
	// 基础中间件
	r.app.Use(recover.New()) // panic恢复
	r.app.Use(fiberLogger.New(fiberLogger.Config{
		Format: "[${ip}]:${port} ${status} - ${method} ${path} ${latency}\n",
	}))

	// 自定义中间件
	r.app.Use(middleware.CORSMiddleware(r.config.Server.CORSOrigins))
	r.app.Use(middleware.RateLimitMiddleware(r.config.Server.RateLimit, r.config.Server.RateLimitWindow))
	r.app.Use(middleware.ErrorMiddleware())

	// 健康检查
	r.app.Get("/health", r.healthCheck)

	// API路由组
	api := r.app.Group("/api")

	// v1 API路由组
	v1 := api.Group("/v1")

	// Register routes
	r.setupAuthRoutes(v1)
	r.setupProtectedRoutes(v1)
	r.setupStatsRoutes(v1)
}

// App 返回Fiber应用实例
func (r *Router) App() *fiber.App {
	return r.app
}

// healthCheck 健康检查端点
func (r *Router) healthCheck(c *fiber.Ctx) error {
	// 检查数据库健康状态
	dbHealthy := r.dbManager.IsHealthy()
	
	status := "ok"
	if !dbHealthy {
		status = "degraded"
	}
	
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Service health check",
		"data": fiber.Map{
			"status":    status,
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   "1.0.0",
			"services": fiber.Map{
				"database": dbHealthy,
				"api":      true,
			},
		},
	})
}

// setupAuthRoutes sets up authentication routes (no JWT required)
func (r *Router) setupAuthRoutes(group fiber.Router) {
	auth := group.Group("/auth")

	// Public authentication routes
	auth.Post("/register", r.authController.Register)
	auth.Post("/login", r.authController.Login)
}

// setupProtectedRoutes sets up JWT-protected routes
func (r *Router) setupProtectedRoutes(group fiber.Router) {
	// Apply JWT middleware to protected routes
	protected := group.Group("", auth.AuthMiddleware(r.jwtService))

	// User profile routes
	protected.Get("/profile", r.authController.GetProfile)
}

// setupStatsRoutes 设置统计相关路由（暂时留空）
func (r *Router) setupStatsRoutes(group fiber.Router) {
	// TODO: 添加统计路由
	group.Get("/stats", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Stats routes - Coming soon",
		})
	})
}
