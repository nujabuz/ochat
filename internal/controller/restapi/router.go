// Package restapi
package restapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	authhandler "github.com/nujabuz/ochat/internal/controller/restapi/handler/auth"
	"github.com/nujabuz/ochat/internal/controller/restapi/middleware"
	"github.com/nujabuz/ochat/internal/usecase"
)

func New(
	app *fiber.App,
	authUseCase usecase.Auth,
) {
	validate := validator.New()
	authHandler := authhandler.New(validate, authUseCase)

	apiGroup := app.Group("/api")
	apiGroup.Use(middleware.Cors())

	apiGroup.Get("/ping", func(ctx fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"ping": "pong"})
	})

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/sign-in", authHandler.SignIn)
	authGroup.Post("/sign-up", authHandler.SignUp)
}
