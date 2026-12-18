// Package user
package user

import (
	"context"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
)

type userUseCase struct {
	repo repository.User
	jwt  jwt.Interface
}

func NewUserUseCase(repo repository.User, jwt jwt.Interface) usecase.User {
	return &userUseCase{repo: repo, jwt: jwt}
}

func (uc *userUseCase) GetUserByID(ctx context.Context, id int64) (*entity.User, error) {
	user, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *userUseCase) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	user, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return user, nil
}
