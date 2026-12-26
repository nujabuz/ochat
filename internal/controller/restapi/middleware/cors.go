// Package middleware
package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func Cors() fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodPatch},
		MaxAge:       30,
	})
}
