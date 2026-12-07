package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RoomHandler struct {
	svc *services.RoomService
	msg MessageFormatter
}

func NewRoomHandler(svc *services.RoomService, entityName string) *RoomHandler {
	return &RoomHandler{
		svc: svc,
		msg: NewMessageFormatter(entityName),
	}
}

func (h *RoomHandler) NewRoom(c *fiber.Ctx) error {
	var data dto.RoomPayload
	err := parseBody(c, &data)
	if err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	r, err := h.svc.NewRoom(data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), r, nil)
}

func (h *RoomHandler) GetRoomByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		handleError(c, err)
	}
	room, err := h.svc.GetRoomByID(id)
	if err != nil {
		handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), room, nil)
}

func (h *RoomHandler) GetAllRoom(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.RoomQueryParams](c)
	if err != nil {
		return handleError(c, err)
	}

	rooms, meta, err := h.svc.GetRoom(*params)
	if err != nil {
		return handleError(c, err)
	}

	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), rooms, meta)
}
