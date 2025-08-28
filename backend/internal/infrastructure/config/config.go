package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Server   ServerConfig
	Log      LogConfig
	OSS      OSSConfig
	Email    EmailConfig
}

// AppConfig contains basic application settings
type AppConfig struct {
	Env  string
	Host string
	Port int
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Type     string
	Path     string
	Host     string
	Port     int
	Name     string
	User     string
	Password string
}

// JWTConfig contains JWT token configuration
type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

// ServerConfig contains HTTP server settings
type ServerConfig struct {
	CORSOrigins     string
	RateLimit       int
	RateLimitWindow time.Duration
}

// LogConfig contains logging configuration
type LogConfig struct {
	Level  string
	Format string
}

// OSSConfig contains Aliyun OSS configuration
type OSSConfig struct {
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
	BucketName      string
	Domain          string // CDN域名
	Region          string
}

// EmailConfig contains email service configuration
type EmailConfig struct {
	SMTPHost        string // 阿里云邮件推送域名
	SMTPPort        int    // 端口 (25, 80, 465)
	SMTPUsername    string // AccessKey ID (兼容原字段名)
	SMTPPassword    string // AccessKey Secret (兼容原字段名)
	AccessKeyID     string // 阿里云AccessKey ID
	AccessKeySecret string // 阿里云AccessKey Secret
	FromEmail       string // 发件人邮箱
	FromName        string // 发件人名称
	FrontendURL     string // 前端网站地址
}

// Load reads configuration from environment variables
func Load() *Config {
	return &Config{
		App: AppConfig{
			Env:  getEnv("APP_ENV", "development"),
			Host: getEnv("APP_HOST", "localhost"),
			Port: getEnvAsInt("APP_PORT", 8080),
		},
		Database: DatabaseConfig{
			Type:     getEnv("DB_TYPE", "mysql"),
			Path:     getEnv("DB_PATH", "./data/phd_job_platform.db"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 3306),
			Name:     getEnv("DB_NAME", "phd_job_platform"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
		},
		JWT: JWTConfig{
			Secret:    getEnv("JWT_SECRET", "your-secret-key"),
			ExpiresIn: getEnvAsDuration("JWT_EXPIRES_IN", time.Hour*24),
		},
		Server: ServerConfig{
			CORSOrigins:     getEnv("CORS_ORIGINS", "http://localhost:3000"),
			RateLimit:       getEnvAsInt("RATE_LIMIT", 100),
			RateLimitWindow: getEnvAsDuration("RATE_LIMIT_WINDOW", time.Minute),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
		OSS: OSSConfig{
			Endpoint:        getEnv("OSS_ENDPOINT", ""),
			AccessKeyID:     getEnv("OSS_ACCESS_KEY_ID", ""),
			AccessKeySecret: getEnv("OSS_ACCESS_KEY_SECRET", ""),
			BucketName:      getEnv("OSS_BUCKET_NAME", ""),
			Domain:          getEnv("OSS_DOMAIN", ""),
			Region:          getEnv("OSS_REGION", "oss-cn-hangzhou"),
		},
		Email: EmailConfig{
			SMTPHost:        getEnv("SMTP_HOST", "smtpdm.aliyun.com"),
			SMTPPort:        getEnvAsInt("SMTP_PORT", 25),
			SMTPUsername:    "", // 不再使用
			SMTPPassword:    "", // 不再使用
			AccessKeyID:     getEnv("ALIBABA_CLOUD_ACCESS_KEY_ID", getEnv("ALIYUN_ACCESS_KEY_ID", "")),
			AccessKeySecret: getEnv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", getEnv("ALIYUN_ACCESS_KEY_SECRET", "")),
			FromEmail:       getEnv("FROM_EMAIL", ""),
			FromName:        getEnv("FROM_NAME", "博士求职平台"),
			FrontendURL:     getEnv("FRONTEND_URL", "http://localhost:3000"),
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return fallback
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}
