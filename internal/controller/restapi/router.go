// Package restapi
package restapi

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/handler"
	"github.com/nujabuz/ochat/internal/controller/restapi/middleware"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
	"github.com/nujabuz/ochat/pkg/logger"
)

func NewRouter(
	log logger.Interface,
	app *fiber.App,
	jwt jwt.Interface,
	userUseCase usecase.User,
	channelUseCase usecase.Channel,
) {
	apiGroup := app.Group("/api")

	h := handler.NewHandler(log, userUseCase, channelUseCase)

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/login", h.UserLogin)
	authGroup.Post("/register", h.UserRegister)

	protected := apiGroup.Use(middleware.Auth(jwt))

	channelGroup := protected.Group("/channels")
	channelGroup.Post("", h.ChannelCreate)
	channelGroup.Get("", h.ChannelGet)
	channelGroup.Delete("", h.ChannelDelete)
	channelGroup.Get("/:name", h.ChannelGetByName)
}
