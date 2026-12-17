package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CheckInHandler struct {
	svc  *services.CheckInService
	msg  MessageFormatter
	name string
}

func NewCheckInHandler(svc *services.CheckInService, entityName string) *CheckInHandler {
	return &CheckInHandler{
		svc:  svc,
		msg:  NewMessageFormatter(entityName),
		name: entityName,
	}
}

func (h *CheckInHandler) NewCheckIn(c *fiber.Ctx) error {
	var data dto.CheckInPayload
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	if user.Role != "admin" || data.UserID == uuid.Nil {
		data.UserID = user.ID
	}

	chk, err := h.svc.CreateCheckIn(data)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), chk, nil)
}

func (h *CheckInHandler) GetAllCheckIn(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.CheckInQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}

	chk, meta, err := h.svc.GetCheckIn(*params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), chk, meta)
}

func (h *CheckInHandler) GetCheckInByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	chk, err := h.svc.GetCheckInByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), chk, nil)
}

func (h *CheckInHandler) GetMyCheckIn(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.CheckInQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}

	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	chk, meta, err := h.svc.GetMyCheckIn(user.ID, *params)
	if err != nil {
		return handleError(c, err)
	}

	message := "fetched " + h.name +
		" with user id: " + user.ID.String() + " successfully"

	return Success(c, fiber.StatusOK, message, chk, meta)
}

func (h *CheckInHandler) GetMyCheckInByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}

	user := GetUserFromLocals(c)
	if user == nil {
		return Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}

	chk, err := h.svc.GetMyCheckInByID(id, user.ID)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), chk, nil)
}

func (h *CheckInHandler) DeleteCheckIn(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}

	chk, err := h.svc.DeleteCheckIn(id)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), chk, nil)
}
