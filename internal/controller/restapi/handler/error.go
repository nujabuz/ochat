package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/entity"
)

func (h *handler) ErrorUseCase(err error) (int, error) {
	if errors.Is(err, entity.ErrInvalidPassword) || errors.Is(err, entity.ErrInvalidUsername) {
		return fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity
	}

	if errors.Is(err, entity.ErrUserNotFound) {
		return fiber.StatusNotFound, fiber.ErrNotFound
	}

	if errors.Is(err, entity.ErrUnauthorized) {
		return fiber.StatusUnauthorized, fiber.ErrUnauthorized
	}

	if errors.Is(err, entity.ErrUserAlreadyExists) {
		return fiber.StatusConflict, fiber.ErrConflict
	}

	h.log.Error("%v", err)

	return fiber.StatusInternalServerError, fiber.ErrInternalServerError
}
