// Package restapi
package restapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	authhandler "github.com/nujabuz/ochat/internal/controller/restapi/handler/auth"
	tokenhandler "github.com/nujabuz/ochat/internal/controller/restapi/handler/token"
	"github.com/nujabuz/ochat/internal/controller/restapi/middleware"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
)

func New(
	app *fiber.App,
	jwt jwt.Interface,
	authUseCase usecase.Auth,
	userUseCase usecase.User,
) {
	validate := validator.New()
	authHandler := authhandler.New(validate, authUseCase)
	tokenHandler := tokenhandler.New(jwt, userUseCase)

	apiGroup := app.Group("/api")
	apiGroup.Use(middleware.Cors())

	tokenGroup := apiGroup.Group("/token")
	tokenGroup.Get("/verify", tokenHandler.Verify)

	apiGroup.Get("/ping", func(ctx fiber.Ctx) error {
		return ctx.JSON(fiber.Map{"ping": "pong"})
	})

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/sign-in", authHandler.SignIn)
	authGroup.Post("/sign-up", authHandler.SignUp)
}
