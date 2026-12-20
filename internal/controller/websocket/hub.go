// Package websocket
package websocket

import (
	"fmt"
	"sync"

	ws "github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/websocket/middleware"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
	"github.com/nujabuz/ochat/pkg/logger"
)

type clients struct {
	mu   sync.RWMutex
	conn map[int64]*ws.Conn
}

func NewHub(log logger.Interface, app *fiber.App, jwt jwt.Interface, msgUseCase usecase.Message) {
	c := &clients{
		conn: make(map[int64]*ws.Conn),
	}

	wsGroup := app.Group("/ws", middleware.Auth(jwt))

	wsGroup.Get("", ws.New(func(ctx *ws.Conn) {
		var (
			mt  int
			msg []byte
			err error
		)

		userID, ok := ctx.Locals("userID").(int64)
		if !ok {
			return
		}

		defer c.Disconnect(ctx, userID)
		if err = c.Connect(ctx, userID); err != nil {
			log.Error("websocket - NewHub - Connect: %v", err)
			return
		}

		for {
			if mt, msg, err = ctx.ReadMessage(); err != nil {
				log.Error("websocket - NewHub - ReadMessage: %v", err)
				break
			}

			if err = c.Broadcast(ctx, mt, msg); err != nil {
				log.Error("websocket - NewHub - WriteMessage: %v", err)
				break
			}
		}
	}))
}

func (c *clients) Connect(ctx *ws.Conn, userID int64) error {
	if c.conn[userID] != nil {
		return fmt.Errorf("user with id %d, already connected", userID)
	}

	c.conn[userID] = ctx

	return nil
}

func (c *clients) Disconnect(ctx *ws.Conn, userID int64) {
	_ = ctx.Close()

	if c.conn[userID] != nil {
		_ = c.conn[userID].Close()
		delete(c.conn, userID)
	}
}

func (c *clients) Broadcast(ctx *ws.Conn, mt int, msg []byte) error {
	for userID := range c.conn {
		user := c.conn[userID]

		if user == ctx {
			continue
		}

		if err := user.WriteMessage(mt, []byte(msg)); err != nil {
			return err
		}
	}

	return nil
}
