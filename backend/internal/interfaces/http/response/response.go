package response

import (
	"github.com/gofiber/fiber/v2"
)

// APIResponse 统一的API响应结构
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo 错误信息结构
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Success 成功响应
func Success(c *fiber.Ctx, data interface{}, message ...string) error {
	msg := "Success"
	if len(message) > 0 {
		msg = message[0]
	}

	return c.JSON(APIResponse{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

// Error 错误响应
func Error(c *fiber.Ctx, statusCode int, code, message string, details ...string) error {
	detail := ""
	if len(details) > 0 {
		detail = details[0]
	}

	return c.Status(statusCode).JSON(APIResponse{
		Success: false,
		Message: "Request failed",
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
			Details: detail,
		},
	})
}

// BadRequest 400错误响应
func BadRequest(c *fiber.Ctx, message string, details ...string) error {
	return Error(c, fiber.StatusBadRequest, "BAD_REQUEST", message, details...)
}

// Unauthorized 401错误响应
func Unauthorized(c *fiber.Ctx, message string, details ...string) error {
	return Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", message, details...)
}

// Forbidden 403错误响应
func Forbidden(c *fiber.Ctx, message string, details ...string) error {
	return Error(c, fiber.StatusForbidden, "FORBIDDEN", message, details...)
}

// NotFound 404错误响应
func NotFound(c *fiber.Ctx, message string, details ...string) error {
	return Error(c, fiber.StatusNotFound, "NOT_FOUND", message, details...)
}

// InternalServerError 500错误响应
func InternalServerError(c *fiber.Ctx, message string, details ...string) error {
	return Error(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", message, details...)
}

// OK 200成功响应
func OK(c *fiber.Ctx, message string, data interface{}) error {
	return c.JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Created 201创建成功响应
func Created(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}
