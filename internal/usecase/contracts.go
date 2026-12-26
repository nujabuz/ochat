// Package usecase
package usecase

import (
	"context"

	"github.com/nujabuz/ochat/internal/entity"
)

type Auth interface {
	SignIn(ctx context.Context, username string, password string) (string, error)
	SignUp(ctx context.Context, username string, password string) error
}

type User interface {
	Rename(ctx context.Context, userID int64, username string) error
	ChangePassword(ctx context.Context, userID int64, prePassword, newPassword string) error
	Search(ctx context.Context, username string) (entity.User, error)
	SearchID(ctx context.Context, id int64) (entity.User, error)
}

type Chat interface {
	Open(ctx context.Context, userID int64, recipientID int64) (entity.Chat, error)
	Delete(ctx context.Context, userID int64, chatID int64) error
	Get(ctx context.Context, userID int64) ([]entity.Chat, error)
}
