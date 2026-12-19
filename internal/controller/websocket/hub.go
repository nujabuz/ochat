// Package websocket
package websocket

import (
	ws "github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/websocket/middleware"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
	"github.com/nujabuz/ochat/pkg/logger"
)

func NewHub(log logger.Interface, app *fiber.App, jwt jwt.Interface, msgUseCase usecase.Message) {
	wsGroup := app.Group("/ws", middleware.Auth(jwt))

	wsGroup.Get("", ws.New(func(ctx *ws.Conn) {
		defer func() { _ = ctx.Close() }()

		var (
			mt  int
			msg []byte
			err error
		)
		for {
			if mt, msg, err = ctx.ReadMessage(); err != nil {
				log.Error("websocket - NewHub - ReadMessage: %v", err)
				break
			}

			if err = ctx.WriteMessage(mt, msg); err != nil {
				log.Error("websocket - NewHub - WriteMessage: %v", err)
				break
			}
		}
	}))
}
