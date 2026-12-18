// Package handler
package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/nujabuz/ochat/internal/usecase"
)

type handler struct {
	validate *validator.Validate

	userUseCase usecase.User
}

func NewHandler(userUseCase usecase.User) *handler {
	return &handler{
		validate:    validator.New(validator.WithRequiredStructEnabled()),
		userUseCase: userUseCase,
	}
}
