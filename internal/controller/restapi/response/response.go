package response

import (
	"github.com/gofiber/fiber/v3"
)

type Response struct {
	Success bool `json:"success"`
	Data    any  `json:"data,omitempty"`
	Error   any  `json:"error,omitempty"`
}

func ResponseFailed(ctx fiber.Ctx, status int, err any) error {
	return ctx.Status(status).JSON(Response{
		Success: false,
		Error:   err,
	})
}

func ResponseSuccess(ctx fiber.Ctx, status int, data any) error {
	return ctx.Status(status).JSON(Response{
		Success: true,
		Data:    data,
	})
}
