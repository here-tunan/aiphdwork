package middleware

import (
	"phd-job-platform/internal/interfaces/http/response"

	"github.com/gofiber/fiber/v2"
)

// ErrorMiddleware 全局错误处理中间件
func ErrorMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		
		if err != nil {
			// 如果是Fiber错误
			if e, ok := err.(*fiber.Error); ok {
				return response.Error(c, e.Code, "FIBER_ERROR", e.Message)
			}
			
			// 其他错误统一处理为500
			return response.InternalServerError(c, "Internal server error", err.Error())
		}
		
		return nil
	}
}