// Package response
package response

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/entity"
)

type httpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type httpErrorOption func(e *httpError)

func NewError(ctx fiber.Ctx, err error, opts ...httpErrorOption) error {
	e := httpError{}

	switch {
	case errors.Is(err, entity.ErrNotFound):
		e.Code = fiber.StatusNotFound
		e.Message = err.Error()
	case errors.Is(err, entity.ErrInvalidCredentials):
		e.Code = fiber.StatusUnauthorized
		e.Message = err.Error()
	case errors.Is(err, entity.ErrAlreadyExists):
		e.Code = fiber.StatusConflict
		e.Message = err.Error()
	default:
		e.Code = fiber.StatusInternalServerError
		e.Message = err.Error()
	}

	for _, opt := range opts {
		opt(&e)
	}

	return ctx.Status(e.Code).JSON(Response{
		Success: false,
		Error:   e,
	})
}

func WithMessage(message string) httpErrorOption {
	return func(e *httpError) {
		e.Message = message
	}
}

func WithCode(code int) httpErrorOption {
	return func(e *httpError) {
		e.Code = code
	}
}
