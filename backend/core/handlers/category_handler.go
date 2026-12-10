package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CategoryHandler struct {
	svc *services.CategoryService
	msg MessageFormatter
}

func NewCategoryHandler(svc *services.CategoryService, entityName string) *CategoryHandler {
	return &CategoryHandler{
		svc: svc,
		msg: NewMessageFormatter(entityName),
	}
}

func (h *CategoryHandler) NewCategory(c *fiber.Ctx) error {
	var data dto.CategoryPayload
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	category, err := h.svc.NewCategory(data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusCreated, h.msg.CreateSuccess(), category, nil)
}

func (h *CategoryHandler) GetAllCategory(c *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.QueryParamBase](c)
	if err != nil {
		return handleError(c, err)
	}

	categories, meta, err := h.svc.GetCategory(*params)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), categories, meta)
}

func (h *CategoryHandler) GetCategoryByID(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}

	category, err := h.svc.GetCategoryByID(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.IndexSuccess(id), category, nil)
}

func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	var data dto.CategoryPayload
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}
	if err := parseBody(c, &data); err != nil {
		return Fail(c, fiber.StatusUnprocessableEntity, err.Error())
	}

	category, err := h.svc.UpdateCategory(id, data)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.UpdateSuccess(id), category, nil)
}

func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := ParseIDQueryParam(c)
	if err != nil {
		return handleError(c, err)
	}

	category, err := h.svc.DeleteCategory(id)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, h.msg.DeleteSuccess(id), category, nil)
}
