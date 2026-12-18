// Package websocket
package websocket

import (
	"context"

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

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		msgs, err := msgUseCase.GetByRoomID(ctx, 1)
		if err != nil {
			log.Error("%v", err)
			return
		}

		for _, m := range msgs {
			if err := c.WriteMessage(ws.TextMessage, []byte(m.Message)); err != nil {
				log.Error("websocket - NewHub - c.WriteMessage: %v", err)
				return
			}
		}

		var (
			mt  int
			msg []byte
		)
		for {
			if mt, msg, err = c.ReadMessage(); err != nil {
				log.Error("websocket - NewHub - c.ReadMessage: %v", err)
				break
			}

			if err := msgUseCase.Store(ctx, 1, 1, string(msg)); err != nil {
				log.Error("%v", err)
				break
			}

			if err = c.WriteMessage(mt, msg); err != nil {
				log.Error("websocket - NewHub - c.WriteMessage: %v", err)
				break
			}
		}
	}))
}
