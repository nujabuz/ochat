// Package auth
package auth

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/request"
	"github.com/nujabuz/ochat/internal/controller/restapi/response"
	"github.com/nujabuz/ochat/internal/usecase"
)

type auth struct {
	validate    *validator.Validate
	authUseCase usecase.Auth
}

func New(validate *validator.Validate, authUseCase usecase.Auth) *auth {
	return &auth{
		validate:    validate,
		authUseCase: authUseCase,
	}
}

func (a *auth) SignIn(ctx fiber.Ctx) error {
	request := request.SignIn{}
	if err := ctx.Bind().JSON(&request); err != nil {
		return response.NewError(ctx, err, response.WithMessage("bad request"), response.WithCode(fiber.StatusBadRequest))
	}

	if err := a.validate.Struct(request); err != nil {
		return response.NewError(ctx, err, response.WithMessage("bad request"), response.WithCode(fiber.StatusBadRequest))
	}

	token, err := a.authUseCase.SignIn(ctx, request.Username, request.Password)
	if err != nil {
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, response.SignIn{Token: token})
}

func (a *auth) SignUp(ctx fiber.Ctx) error {
	request := request.SignUp{}
	if err := ctx.Bind().JSON(&request); err != nil {
		return response.NewError(ctx, err, response.WithMessage("bad request"), response.WithCode(fiber.StatusBadRequest))
	}

	if err := a.validate.Struct(request); err != nil {
		return response.NewError(ctx, err, response.WithMessage("bad request"), response.WithCode(fiber.StatusBadRequest))
	}

	if err := a.authUseCase.SignUp(ctx, request.Username, request.Password); err != nil {
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, nil)
}
