package utils

import "github.com/gofiber/fiber/v3"

func SuccessResponse(c fiber.Ctx, message string, data interface{}, statusCode int) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"status":  "ok",
		"message": message,
		"data":    data,
	})
}

func ErrorResponse(c fiber.Ctx, message string, statusCode int) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"status":  "error",
		"message": message,
	})
}

func ErrorDetailResponse(c fiber.Ctx, message string, details interface{}, statusCode int) error {
	return c.Status(statusCode).JSON(fiber.Map{
		"status":  "error",
		"message": message,
		"details": details,
	})
}

func PaginatedResponse(c fiber.Ctx, data interface{}, total int64, page int, limit int) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
		"data":   data,
		"pagination": fiber.Map{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}
