// Package middleware
package middleware

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/response"
	"github.com/nujabuz/ochat/pkg/jwt"
)

const bearerParts = 2

func Auth(jwt *jwt.Manager) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		header := ctx.Get("Authorization")
		if header == "" {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, fmt.Errorf("missing authorization header"))
		}

		parts := strings.SplitN(header, " ", bearerParts)
		if len(parts) != bearerParts || parts[0] != "Bearer" {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, fmt.Errorf("invalid authorization header format"))
		}

		userID, err := jwt.ParseToken(parts[1])
		if err != nil {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, fmt.Errorf("invalid token"))
		}

		ctx.Locals("userID", userID)

		return ctx.Next()
	}
}
