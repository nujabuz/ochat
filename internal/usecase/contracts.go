// Package usecase
package usecase

import (
	"context"

	"github.com/nujabuz/ochat/internal/entity"
)

type User interface {
	Login(ctx context.Context, username string, password string) (string, error)
	Register(ctx context.Context, username string, password string) error
	GetUserByUsername(ctx context.Context, username string) (*entity.User, error)
	GetUserByID(ctx context.Context, id int64) (*entity.User, error)
}

type Message interface {
	Store(ctx context.Context, roomID int64, senderID int64, msg string) (entity.Message, error)
	GetByRoomID(ctx context.Context, roomID int64) ([]entity.Message, error)
}
