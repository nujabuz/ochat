// Package repository
package repository

import (
	"context"

	"github.com/nujabuz/ochat/internal/entity"
)

type User interface {
	Store(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
}

type Message interface {
	Store(ctx context.Context, msg *entity.Message) error
	GetByRoomID(ctx context.Context, roomID int64) ([]entity.Message, error)
}
