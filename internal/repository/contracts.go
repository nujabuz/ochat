// Package repository
package repository

import (
	"context"

	"github.com/nujabuz/ochat/internal/entity"
)

type User interface {
	Store(ctx context.Context, user *entity.User) error
	UpdateUsername(ctx context.Context, id int64, username string) error
	UpdatePassword(ctx context.Context, id int64, password string) error
	GetByUsername(ctx context.Context, username string) (entity.User, error)
	GetByID(ctx context.Context, id int64) (entity.User, error)
}
