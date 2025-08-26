package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestCORSMiddleware(t *testing.T) {
	// 创建Fiber应用
	app := fiber.New()
	
	// 添加CORS中间件
	app.Use(CORSMiddleware("http://localhost:3000"))
	
	// 添加测试路由
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "test"})
	})
	
	// 创建测试请求
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	
	// 执行请求
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	
	// 检查响应状态码
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	
	// 检查CORS头
	corsHeader := resp.Header.Get("Access-Control-Allow-Origin")
	if corsHeader != "http://localhost:3000" {
		t.Errorf("Expected Access-Control-Allow-Origin: http://localhost:3000, got: %s", corsHeader)
	}
}

func TestCORSMiddleware_Preflight(t *testing.T) {
	app := fiber.New()
	app.Use(CORSMiddleware("*"))
	
	// OPTIONS预检请求
	req := httptest.NewRequest("OPTIONS", "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "Content-Type")
	
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Preflight request failed: %v", err)
	}
	
	// 预检请求应该返回204或200
	if resp.StatusCode != fiber.StatusNoContent && resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 204 or 200 for preflight, got %d", resp.StatusCode)
	}
	
	// 检查预检响应头
	allowMethods := resp.Header.Get("Access-Control-Allow-Methods")
	if allowMethods == "" {
		t.Error("Access-Control-Allow-Methods header should be present")
	}
}