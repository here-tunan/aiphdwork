package router

import (
	"errors"
	"phd-job-platform/internal/application/service"
	"phd-job-platform/internal/infrastructure/auth"
	"phd-job-platform/internal/infrastructure/config"
	"phd-job-platform/internal/infrastructure/database/repository"
	"phd-job-platform/internal/infrastructure/email"
	"phd-job-platform/internal/infrastructure/logger"
	"phd-job-platform/internal/infrastructure/storage"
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
	authService         *service.AuthService
	verificationService *service.VerificationService
	companyService      *service.CompanyService
	jobService          *service.JobService
	applicationService  *service.ApplicationService
	jobseekerService    *service.JobseekerService
	jwtService          *auth.JWTService
	passwordService     *auth.PasswordService
	emailService        *email.EmailService
	ossService          *storage.OSSService

	// Controllers
	authController        *controller.AuthController
	companyController     *controller.CompanyController
	jobController         *controller.JobController
	applicationController *controller.ApplicationController
	jobseekerController   *controller.JobseekerController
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

	// Initialize email service
	var emailService *email.EmailService
	if cfg.Email.SMTPHost != "" {
		emailService, _ = email.NewEmailService(&cfg.Email)
	}

	// Initialize OSS service
	var ossService *storage.OSSService
	if cfg.OSS.AccessKeyID != "" {
		ossService, _ = storage.NewOSSService(&cfg.OSS)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(dbManager.Engine())
	verificationTokenRepo := repository.NewVerificationTokenRepository(dbManager.Engine())
	companyRepo := repository.NewCompanyRepository(dbManager.Engine())
	jobRepo := repository.NewJobRepository(dbManager.Engine())
	applicationRepo := repository.NewApplicationRepository(dbManager.Engine())
	jobseekerRepo := repository.NewJobseekerRepository(dbManager.Engine())

	// Initialize application services
	authService := service.NewAuthService(userRepo, companyRepo, jobseekerRepo, passwordService, jwtService)
	verificationService := service.NewVerificationService(verificationTokenRepo, userRepo, emailService, &cfg.Email)
	companyService := service.NewCompanyService(companyRepo, userRepo)
	jobService := service.NewJobService(jobRepo, companyRepo)
	applicationService := service.NewApplicationService(applicationRepo, jobRepo, jobseekerRepo)
	jobseekerService := service.NewJobseekerService(jobseekerRepo, userRepo)

	// Initialize controllers
	authController := controller.NewAuthController(authService, verificationService, ossService)
	companyController := controller.NewCompanyController(companyService)
	jobController := controller.NewJobController(jobService)
	applicationController := controller.NewApplicationController(applicationService)
	jobseekerController := controller.NewJobseekerController(jobseekerService)

	return &Router{
		app:                   app,
		config:                cfg,
		logger:                log,
		dbManager:             dbManager,
		authService:           authService,
		verificationService:   verificationService,
		companyService:        companyService,
		jobService:            jobService,
		applicationService:    applicationService,
		jobseekerService:      jobseekerService,
		jwtService:            jwtService,
		passwordService:       passwordService,
		emailService:          emailService,
		ossService:            ossService,
		authController:        authController,
		companyController:     companyController,
		jobController:         jobController,
		applicationController: applicationController,
		jobseekerController:   jobseekerController,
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
	r.setupCompanyRoutes(v1)
	r.setupJobRoutes(v1)
	r.setupJobseekerRoutes(v1)
	r.setupApplicationRoutes(v1)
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

	// Email verification routes
	auth.Get("/verify-email", r.authController.VerifyEmail)

	// Password reset routes
	auth.Post("/forgot-password", r.authController.SendPasswordResetEmail)
	auth.Post("/reset-password", r.authController.ResetPassword)
}

// setupProtectedRoutes sets up JWT-protected routes
func (r *Router) setupProtectedRoutes(group fiber.Router) {
	// Apply JWT middleware only to specific protected routes
	jwtMiddleware := middleware.JWTMiddleware(r.jwtService)

	// User profile routes
	group.Get("/profile", jwtMiddleware, r.authController.GetProfile)

	// Email verification (authenticated)
	group.Post("/auth/send-verification-email", jwtMiddleware, r.authController.SendEmailVerification)

	// File upload routes
	group.Post("/upload/avatar", jwtMiddleware, r.authController.UploadAvatar)
	group.Post("/upload/company-logo", jwtMiddleware, r.authController.UploadCompanyLogo)
}

// setupCompanyRoutes sets up company-related routes
func (r *Router) setupCompanyRoutes(group fiber.Router) {
	companies := group.Group("/companies")

	// Protected routes with specific paths (must come before /:id)
	jwtMiddleware := middleware.JWTMiddleware(r.jwtService)
	companies.Get("/me", jwtMiddleware, r.companyController.GetMyCompany)
	companies.Put("/me", jwtMiddleware, r.companyController.UpdateCompany)
	companies.Post("/", jwtMiddleware, r.companyController.CreateCompany)

	// Company application management routes - need company role middleware to set company_id
	companyRepo := repository.NewCompanyRepository(r.dbManager.Engine())
	companyRoleMiddleware := middleware.CompanyRoleMiddleware(companyRepo)

	companies.Get("/applications", jwtMiddleware, companyRoleMiddleware, r.applicationController.ListCompanyApplications)
	companies.Get("/applications/stats", jwtMiddleware, companyRoleMiddleware, r.applicationController.GetApplicationStats)
	companies.Put("/applications/:id/status", jwtMiddleware, companyRoleMiddleware, r.applicationController.UpdateApplicationStatus)

	// Public routes (/:id must come after specific paths like /me and /applications)
	companies.Get("/", r.companyController.ListCompanies)
	companies.Get("/:id", r.companyController.GetCompany)
}

// setupJobRoutes sets up job-related routes
func (r *Router) setupJobRoutes(group fiber.Router) {
	jobs := group.Group("/jobs")

	// Protected routes that need to come before /:id to avoid conflicts
	jwtMiddleware := middleware.JWTMiddleware(r.jwtService)
	jobs.Get("/me", jwtMiddleware, r.jobController.ListMyJobs)
	jobs.Get("/stats", jwtMiddleware, r.jobController.GetJobStats)

	// Public routes
	jobs.Get("/", r.jobController.ListJobs)
	jobs.Get("/:id", r.jobController.GetJob)

	// More protected routes
	jobs.Post("/", jwtMiddleware, r.jobController.CreateJob)
	jobs.Put("/:id", jwtMiddleware, r.jobController.UpdateJob)
	jobs.Delete("/:id", jwtMiddleware, r.jobController.DeleteJob)
}

// setupJobseekerRoutes sets up jobseeker-related routes
func (r *Router) setupJobseekerRoutes(group fiber.Router) {
	jobseekers := group.Group("/jobseekers")

	jwtMiddleware := middleware.JWTMiddleware(r.jwtService)

	// Protected routes with specific paths (must come before /:id)
	jobseekers.Get("/me", jwtMiddleware, r.jobseekerController.GetMyJobseeker)
	jobseekers.Put("/me", jwtMiddleware, r.jobseekerController.UpdateJobseeker)
	jobseekers.Delete("/me", jwtMiddleware, r.jobseekerController.DeleteJobseeker)

	// Public/Admin routes
	jobseekers.Get("/", r.jobseekerController.ListJobseekers) // Admin or public listing
	jobseekers.Get("/:id", r.jobseekerController.GetJobseeker)

	// Create jobseeker profile
	jobseekers.Post("/", jwtMiddleware, r.jobseekerController.CreateJobseeker)
}

// setupApplicationRoutes sets up application-related routes (jobseeker side)
func (r *Router) setupApplicationRoutes(group fiber.Router) {
	applications := group.Group("/applications")

	jwtMiddleware := middleware.JWTMiddleware(r.jwtService)

	// Jobseeker routes - specific paths must come before /:id
	applications.Get("/me/stats", jwtMiddleware, r.applicationController.GetJobseekerApplicationStats)
	applications.Get("/me", jwtMiddleware, r.applicationController.ListMyApplications)
	applications.Post("/", jwtMiddleware, r.applicationController.CreateApplication)
	applications.Get("/:id", jwtMiddleware, r.applicationController.GetApplicationByID)
	applications.Delete("/:id", jwtMiddleware, r.applicationController.WithdrawApplication)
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
