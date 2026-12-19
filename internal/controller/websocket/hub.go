// Package websocket
package websocket

import (
	"context"
	"strconv"
	"sync"

	ws "github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/logger"
)

func NewHub(log logger.Interface, app *fiber.App, msgUseCase usecase.Message) {
	rooms := make(map[int64]map[*ws.Conn]struct{})

	wsGroup := app.Group("/ws", func(ctx fiber.Ctx) error {
		if ws.IsWebSocketUpgrade(ctx) {
			ctx.Locals("allowed", true)
			return ctx.Next()
		}

		return fiber.ErrUpgradeRequired
	})

	rooms[1] = make(map[*ws.Conn]struct{})
	wsGroup.Get("/:roomID", ws.New(func(c *ws.Conn) {
		defer func() { _ = c.Close() }()

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		id, err := strconv.ParseInt(c.Params("roomID"), 10, 64)
		if err != nil {
			log.Error("websocket - NewHub - strconv.ParseInt: %v", err)
			return
		}
		rooms[id][c] = struct{}{}

		msgs, err := msgUseCase.GetByRoomID(ctx, 1)
		if err != nil {
			log.Error("%v", err)
			return
		}

		if err := c.WriteJSON(msgs); err != nil {
			log.Error("websocket - NewHub - c.WriteJSON: %v", err)
			return
		}

		var (
			msgString []byte
			msg       entity.Message
			mu        sync.Mutex
		)
		for {
			if _, msgString, err = c.ReadMessage(); err != nil {
				log.Error("websocket - NewHub - c.ReadMessage: %v", err)
				break
			}

			if msg, err = msgUseCase.Store(ctx, id, 1, string(msgString)); err != nil {
				log.Error("%v", err)
				break
			}
			log.Info("Total conn: %d", len(rooms[id]))

			for conn := range rooms[id] {
				mu.Lock()

				if err := conn.WriteJSON(msg); err != nil {
					log.Error("websocket - NewHub - c.WriteJSON: %v", err)
					break
				}

				mu.Unlock()
			}

		}
	}))
}
