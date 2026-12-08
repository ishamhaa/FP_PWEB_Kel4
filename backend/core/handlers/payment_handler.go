package handlers

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	svc *services.PaymentService
	msg MessageFormatter
}

func NewPaymentHandler(svc *services.PaymentService, entityName string) *PaymentHandler {
	return &PaymentHandler{svc: svc, msg: NewMessageFormatter(entityName)}
}

func (h *PaymentHandler) NewPayment(c *fiber.Ctx) error {
	var data dto.PaymentPayload
	err := parseBody(c, &data)
	if err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	p, err := h.svc.CreatePayment(data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), p, nil)
}

func (h *PaymentHandler) GetAllPayment(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.QueryParamBase](c)
	if err != nil {
		return handleError(c, err)
	}
	payments, meta, err := h.svc.GetPayment(*params)
	if err != nil {
		return handleError(c, err)
	}
	if len(payments) == 0 {
		return handleError(c, models.ErrNotFound)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), payments, meta)
}

func (h *PaymentHandler) GetPaymentByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	room, err := h.svc.GetPaymentByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), room, nil)
}

func (h PaymentHandler) MidtransUpdatePayment(c *fiber.Ctx) error {
	return errors.New("Implement me")
}

func (h PaymentHandler) DeletePayment(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	payment, err := h.svc.DeletePayment(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), payment, nil)
}
