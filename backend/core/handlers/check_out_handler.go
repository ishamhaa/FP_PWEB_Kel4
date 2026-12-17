package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CheckOutHandler struct {
	svc  *services.CheckOutService
	msg  MessageFormatter
	name string
}

func NewCheckOutHandler(
	svc *services.CheckOutService,
	entityName string,
) *CheckOutHandler {
	return &CheckOutHandler{
		svc:  svc,
		msg:  NewMessageFormatter(entityName),
		name: entityName,
	}
}

// NewCheckOut membuat checkout untuk pengguna yang sedang login.
func (h *CheckOutHandler) NewCheckOut(c *fiber.Ctx) error {
	var data dto.CheckOutPayload
	if err := parseBody(c, &data); err != nil {
		return Fail(
			c,
			fiber.StatusUnprocessableEntity,
			err.Error(),
		)
	}

	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	if user == nil {
		return Fail(
			c,
			fiber.StatusUnauthorized,
			models.ErrNotLogin.Error(),
		)
	}

	checkout, err := h.svc.CreateCheckOut(user.ID, data)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), checkout, nil)
}

// GetAllCheckOut mengambil seluruh data checkout untuk admin.
func (h *CheckOutHandler) GetAllCheckOut(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.RoomQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}

	checkouts, meta, err := h.svc.GetCheckOut(*params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), checkouts, meta)
}

func (h *CheckOutHandler) GetMyCheckOut(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.RoomQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	checkouts, meta, err := h.svc.GetMyCheckOut(user.ID, *params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), checkouts, meta)
}

func (h *CheckOutHandler) GetCheckOutByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	checkout, err := h.svc.GetCheckOutByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), checkout, nil)
}

func (h *CheckOutHandler) GetMyCheckOutByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	checkout, err := h.svc.GetMyCheckOutByID(id, user.ID)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), checkout, nil)
}

func (h *CheckOutHandler) DeleteCheckOut(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	checkout, err := h.svc.DeleteCheckOut(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), checkout, nil)
}
