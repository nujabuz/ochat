// Package restapi
package restapi

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/handler"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/logger"
)

func NewRouter(log logger.Interface, app *fiber.App, userUseCase usecase.User) {
	apiGroup := app.Group("/api")

	h := handler.NewHandler(log, userUseCase)

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/login", h.UserLogin)
	authGroup.Post("/register", h.UserRegister)

	protected := apiGroup.Use(func(ctx fiber.Ctx) error {
		log.Info("Hello World")
		return ctx.Next()
	})

	channelGroup := protected.Group("/channel")
	channelGroup.Get("/:name", func(ctx fiber.Ctx) error {
		return ctx.SendString(ctx.Params("name"))
	})
}
