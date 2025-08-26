package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// CORSMiddleware 创建CORS中间件
func CORSMiddleware(allowOrigins string) fiber.Handler {
	config := cors.Config{
		AllowOrigins:  allowOrigins,
		AllowMethods:  "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:  "Origin,Content-Type,Accept,Authorization,X-Requested-With",
		ExposeHeaders: "Content-Length,Access-Control-Allow-Origin,Access-Control-Allow-Headers,Cache-Control,Content-Language,Content-Type",
	}
	
	// 只有当不是通配符时才允许凭证
	if allowOrigins != "*" {
		config.AllowCredentials = true
	}
	
	return cors.New(config)
}