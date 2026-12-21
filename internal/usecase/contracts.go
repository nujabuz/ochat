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

type Channel interface {
	Store(ctx context.Context, OwnerID int64, name string) error
	Delete(ctx context.Context, id int64, ownerID int64) error
	GetByName(ctx context.Context, name string) (*entity.Channel, error)
	GetByOwnerID(ctx context.Context, ownerID int64) ([]entity.Channel, error)
	GetMembers(ctx context.Context, id int64) ([]entity.ChannelMember, error)
	GetMessages(ctx context.Context, id int64) ([]entity.ChannelMessage, error)
}
