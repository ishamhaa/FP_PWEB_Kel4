
package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
)

type CheckOutHandler struct {
	svc  *services.CheckOutService
	msg  MessageFormatter
	name string
}

func NewCheckOutHandler(svc *services.CheckOutService, entityName string) *CheckOutHandler {
	return &CheckOutHandler{
		svc:  svc,
		msg:  NewMessageFormatter(entityName),
		name: entityName,
	}
}

func (h *CheckOutHandler) NewCheckOut(c *fiber.Ctx) error {
	var data dto.CheckOutPayload

	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	user := GetUserFromLocals(c)

	checkout, err := h.svc.CreateCheckOut(user.ID, data)
	if err != nil {
		return handleError(c, err)
	}

	return Success(
		c,
		fiber.StatusCreated,
		h.msg.CreateSuccess(),
		checkout,
		nil,
	)
}

func (h *CheckOutHandler) GetAllCheckOut(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.QueryParamBase](c)
	if err != nil {
		return handleError(c, err)
	}

	checkouts, meta, err := h.svc.GetCheckOut(*params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(
		c,
		fiber.StatusOK,
		"fetched "+h.name+" successfully",
		checkouts,
		meta,
	)
}
