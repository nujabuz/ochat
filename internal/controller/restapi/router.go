// Package restapi
package restapi

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/handler"
	"github.com/nujabuz/ochat/internal/usecase"
)

func NewRouter(app *fiber.App, userUseCase usecase.User) {
	apiGroup := app.Group("/api")

	h := handler.NewHandler(userUseCase)

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/login", h.UserLogin)
	authGroup.Post("/register", h.UserRegister)
}
