package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/pkg/jwt"
)

func Auth(jwt jwt.Interface) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		return ctx.Next()
	}
}
