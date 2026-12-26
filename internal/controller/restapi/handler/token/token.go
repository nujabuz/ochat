// Package token
package token

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/response"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/jwt"
)

type token struct {
	jwt         jwt.Interface
	userUseCase usecase.User
}

func New(jwt jwt.Interface, userUseCase usecase.User) *token {
	return &token{
		jwt:         jwt,
		userUseCase: userUseCase,
	}
}

func (t *token) Verify(ctx fiber.Ctx) error {
	accessToken := strings.Split(ctx.Get("Authorization"), " ")

	if len(accessToken) != 2 || accessToken[0] != "Bearer" {
		return response.NewError(ctx, fiber.ErrUnauthorized, response.WithMessage("invalid token format"))
	}

	idString, err := t.jwt.ParseToken(accessToken[1])
	if err != nil {
		return response.NewError(ctx, fiber.ErrUnauthorized, response.WithMessage("invalid token"))
	}

	userID, err := strconv.ParseInt(idString, 10, 64)
	if err != nil {
		return response.NewError(ctx, fiber.ErrUnauthorized, response.WithMessage("invalid token"))
	}

	user, err := t.userUseCase.SearchID(ctx, userID)
	if err != nil {
		return response.NewError(ctx, fiber.ErrUnauthorized, response.WithMessage("invalid token"))
	}

	return response.New(ctx, fiber.StatusOK, response.User{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}
