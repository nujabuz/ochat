// Package middleware
package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/response"
	"github.com/nujabuz/ochat/pkg/jwt"
)

const bearerParts = 2

func Auth(jwt jwt.Interface) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		header := ctx.Get("Authorization")
		if header == "" {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, "missing authorization header")
		}

		parts := strings.SplitN(header, " ", bearerParts)
		if len(parts) != bearerParts || parts[0] != "Bearer" {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, "invalid authorization header format")
		}

		userIDString, err := jwt.ParseToken(parts[1])
		if err != nil {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, "invalid token")
		}

		userID, err := strconv.ParseInt(userIDString, 10, 64)
		if err != nil {
			return response.ResponseFailed(ctx, fiber.StatusUnauthorized, "invalid token")
		}

		ctx.Locals("userID", userID)

		return ctx.Next()
	}
}
