package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/request"
	"github.com/nujabuz/ochat/internal/controller/restapi/response"
	"github.com/nujabuz/ochat/internal/entity"
)

func (h *handler) ChannelCreate(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	request := request.ChannelCreate{}
	if err := ctx.Bind().JSON(&request); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if err := h.validate.Struct(request); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if userID != request.OwnerID {
		return response.ResponseFailed(ctx, fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity)
	}

	if err := h.channelUseCase.Store(ctx, request.OwnerID, request.Name); err != nil {
		s, err := h.ErrorUseCase(err)
		return response.ResponseFailed(ctx, s, err)
	}

	return response.ResponseSuccess(ctx, fiber.StatusCreated, nil)
}

func (h *handler) ChannelGet(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	channels, err := h.channelUseCase.GetByOwnerID(ctx, userID)
	if err != nil {
		s, err := h.ErrorUseCase(err)
		return response.ResponseFailed(ctx, s, err)
	}

	if channels == nil {
		channels = []entity.Channel{}
	}

	return response.ResponseSuccess(ctx, fiber.StatusOK, channels)
}

func (h *handler) ChannelGetByName(ctx fiber.Ctx) error {
	name := ctx.Params("name")
	if name == "" {
		return response.ResponseFailed(ctx, fiber.StatusNotFound, fiber.ErrNotFound)
	}

	channel, err := h.channelUseCase.GetByName(ctx, name)
	if err != nil {
		s, err := h.ErrorUseCase(err)
		return response.ResponseFailed(ctx, s, err)
	}

	return response.ResponseSuccess(ctx, fiber.StatusOK, channel)
}

func (h *handler) ChannelDelete(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	request := request.ChannelDelete{}
	if err := ctx.Bind().JSON(&request); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if err := h.validate.Struct(request); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if err := h.channelUseCase.Delete(ctx, request.ID, userID); err != nil {
		s, err := h.ErrorUseCase(err)
		return response.ResponseFailed(ctx, s, err)
	}

	return response.ResponseSuccess(ctx, fiber.StatusOK, nil)
}
