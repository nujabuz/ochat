// Package user
package user

import (
	"context"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
	"github.com/nujabuz/ochat/internal/usecase"
)

type userUC struct {
	userRepo repository.User
}

func New(userRepo repository.User) usecase.User {
	return &userUC{userRepo: userRepo}
}

func (u *userUC) Rename(ctx context.Context, userID int64, username string) error { return nil }
func (u *userUC) ChangePassword(ctx context.Context, userID int64, prePassword, newPassword string) error {
	return nil
}

func (u *userUC) Search(ctx context.Context, username string) (entity.User, error) {
	return entity.User{}, nil
}

func (u *userUC) SearchID(ctx context.Context, id int64) (entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return entity.User{}, err
	}

	if user == (entity.User{}) {
		return entity.User{}, fmt.Errorf("%w: user not found", entity.ErrNotFound)
	}

	return user, nil
}
