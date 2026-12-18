// Package websocket
package websocket

import (
	ws "github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/logger"
)

func NewHub(log logger.Interface, app *fiber.App, msgUseCase usecase.Message) {
	wsGroup := app.Group("/ws", func(ctx fiber.Ctx) error {
		if ws.IsWebSocketUpgrade(ctx) {
			ctx.Locals("allowed", true)
			return ctx.Next()
		}

		return fiber.ErrUpgradeRequired
	})

	wsGroup.Get("/:roomID", ws.New(func(c *ws.Conn) {
		defer func() { _ = c.Close() }()

		var (
			mt  int
			msg []byte
			err error
		)
		for {
			if mt, msg, err = c.ReadMessage(); err != nil {
				log.Error("websocket - NewHub - s.ReadMessage: %v", err)
				break
			}
			log.Info("%s", msg)

			if err = c.WriteMessage(mt, msg); err != nil {
				log.Error("websocket - NewHub - s.WriteMessage: %v", err)
				break
			}
		}
	}))
}
