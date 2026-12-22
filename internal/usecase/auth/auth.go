// Package auth
package auth

import (
	"context"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type auth struct {
	jwt      jwt.Interface
	userRepo repository.User
}

func New(jwt jwt.Interface, userRepo repository.User) usecase.Auth {
	return &auth{jwt: jwt, userRepo: userRepo}
}

func (uc *auth) SignIn(ctx context.Context, username string, password string) (string, error) {
	user, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return "", err
	}

	if user == (entity.User{}) {
		return "", fmt.Errorf("%w: username or password is wrong", entity.ErrInvalidCredentials)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("%w: username or password is wrong", entity.ErrInvalidCredentials)
	}

	token, err := uc.jwt.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (uc *auth) SignUp(ctx context.Context, username string, password string) error {
	existing, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return err
	}

	if existing != (entity.User{}) {
		return fmt.Errorf("%w: username is already in use", entity.ErrAlreadyExists)
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("%w: failed when hashing the password", entity.ErrInternalServer)
	}

	user := entity.User{
		Username: username,
		Password: string(hashPassword),
	}

	if err := uc.userRepo.Store(ctx, &user); err != nil {
		return err
	}

	return nil
}
