package handlers

import (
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
	return &CheckInHandler{svc: svc, msg: NewMessageFormatter(entityName), name: entityName}
}

func (h *CheckInHandler) NewCheckIn(c *fiber.Ctx) error {
	var data dto.CheckInPayload
	err := parseBody(c, &data)
	if err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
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

func (h *CheckInHandler) GetMyCheckIn(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.CheckInQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}
	user := GetUserFromLocals(c)
	chk, meta, err := h.svc.GetMyCheckIn(user.ID, *params)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, "fetched "+h.name+" with user id: "+user.ID.String()+" successfully", chk, meta)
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
