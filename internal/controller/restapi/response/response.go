package response

import "github.com/gofiber/fiber/v3"

type Response struct {
	Success bool      `json:"success"`
	Data    any       `json:"data,omitempty"`
	Error   httpError `json:"error,omitempty"`
}

func New(ctx fiber.Ctx, status int, data any) error {
	return ctx.Status(status).JSON(Response{
		Success: true,
		Data:    data,
	})
}
