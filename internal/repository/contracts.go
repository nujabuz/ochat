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

type Channel interface {
	Store(ctx context.Context, channel *entity.Channel) error
	Delete(ctx context.Context, id int64) error
	GetByName(ctx context.Context, name string) (*entity.Channel, error)
	GetByID(ctx context.Context, id int64) (*entity.Channel, error)
	GetByOwnerID(ctx context.Context, ownerID int64) ([]entity.Channel, error)
	GetMembers(ctx context.Context, id int64) ([]entity.ChannelMember, error)
}
