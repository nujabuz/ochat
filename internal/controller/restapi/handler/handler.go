// Package handler
package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/nujabuz/ochat/internal/usecase"
	"github.com/nujabuz/ochat/pkg/logger"
)

type handler struct {
	log      logger.Interface
	validate *validator.Validate

	userUseCase    usecase.User
	channelUseCase usecase.Channel
}

func NewHandler(log logger.Interface, userUseCase usecase.User, channelUseCase usecase.Channel) *handler {
	return &handler{
		log:            log,
		validate:       validator.New(validator.WithRequiredStructEnabled()),
		userUseCase:    userUseCase,
		channelUseCase: channelUseCase,
	}
}
