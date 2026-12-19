// Package middleware
package middleware

import (
	"strconv"

	ws "github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/pkg/jwt"
)

func Auth(jwt jwt.Interface) func(fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		if !ws.IsWebSocketUpgrade(ctx) {
			return fiber.ErrUpgradeRequired
		}

		token := ctx.Query("token")

		sub, err := jwt.ParseToken(token)
		if err != nil {
			return fiber.ErrUnauthorized
		}

		userID, err := strconv.ParseInt(sub, 10, 64)
		if err != nil {
			return fiber.ErrUnauthorized
		}

		ctx.Locals("userID", userID)

		return ctx.Next()
	}
}
