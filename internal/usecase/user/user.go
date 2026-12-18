// Package user
package user

import (
	"context"
	"time"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	repo repository.User
	jwt  jwt.Interface
}

func NewUserUseCase(repo repository.User, jwt jwt.Interface) usecase.User {
	return &userUseCase{repo: repo, jwt: jwt}
}

func (uc *userUseCase) Login(ctx context.Context, username string, password string) (string, error) {
	user, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		return "", err
	}

	if user == nil {
		return "", entity.ErrUnauthorized
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", entity.ErrUnauthorized
	}

	token, err := uc.jwt.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (uc *userUseCase) Register(ctx context.Context, username string, password string) error {
	existingUser, err := uc.repo.GetByUsername(ctx, username)
	if err != nil {
		return err
	}

	if existingUser != nil {
		return entity.ErrUserAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := entity.User{
		Username:  username,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	if err := uc.repo.Store(ctx, &user); err != nil {
		return err
	}

	return nil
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
