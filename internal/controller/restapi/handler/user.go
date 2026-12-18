package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/ochat/internal/controller/restapi/request"
	"github.com/nujabuz/ochat/internal/controller/restapi/response"
)

func (h *handler) UserLogin(ctx fiber.Ctx) error {
	req := request.UserLogin{}
	if err := ctx.Bind().JSON(&req); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if err := h.validate.Struct(req); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	token, err := h.userUseCase.Login(ctx, req.Username, req.Password)
	if err != nil {
		s, err := response.ErrorUseCase(err)
		return response.ResponseFailed(ctx, s, err)
	}

	return response.ResponseSuccess(ctx, fiber.StatusOK, response.UserLogin{Token: token})
}

func (h *handler) UserRegister(ctx fiber.Ctx) error {
	req := request.UserRegister{}
	if err := ctx.Bind().JSON(&req); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if err := h.validate.Struct(req); err != nil {
		return response.ResponseFailed(ctx, fiber.StatusBadRequest, fiber.ErrBadRequest)
	}

	if err := h.userUseCase.Register(ctx, req.Username, req.Password); err != nil {
		s, err := response.ErrorUseCase(err)
		return response.ResponseFailed(ctx, s, err)
	}

	return response.ResponseSuccess(ctx, fiber.StatusCreated, nil)
}
