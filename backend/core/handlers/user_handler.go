package handlers

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	svc    *services.UserService
	secure bool
	msg    MessageFormatter
}

func NewUserHandler(svc *services.UserService, secure bool, entityName string) *UserHandler {
	return &UserHandler{
		svc:    svc,
		secure: secure,
		msg:    NewMessageFormatter(entityName),
	}
}

func (h *UserHandler) SetAuthCookies(ctx *fiber.Ctx, access, refresh string) {
	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTAccessKey,
		Value:    access,
		Path:     "/",
		MaxAge:   int(services.AccessTTL.Seconds()),
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Lax",
	})

	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTRefreshKey,
		Value:    refresh,
		Path:     "/",
		MaxAge:   int(services.RefreshTTL.Seconds()),
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Strict",
	})
}

func (h *UserHandler) ClearAuthCookies(ctx *fiber.Ctx) {
	past := time.Now().Add(-time.Hour)

	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTAccessKey,
		Value:    "",
		Path:     "/",
		Expires:  past,
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Lax",
	})

	ctx.Cookie(&fiber.Cookie{
		Name:     configs.JWTRefreshKey,
		Value:    "",
		Path:     "/",
		Expires:  past,
		HTTPOnly: true,
		Secure:   h.secure,
		SameSite: "Strict",
	})
}

func (h *UserHandler) Register(ctx *fiber.Ctx) error {
	var data dto.RegisterUserNewPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}

	if data.ConfirmPassword != data.Password {
		return Fail(ctx, fiber.StatusBadRequest, "password and confirm password mismatch")
	}

	u, err := h.svc.RegisterUser(dto.RegisterUserPayload{
		RegisterUserNewPayload: data,
		Role:                   "user",
	})
	if err != nil {
		return handleError(ctx, err)
	}

	return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
}

func (h *UserHandler) RegisterByAdmin(ctx *fiber.Ctx) error {
	var data dto.RegisterUserPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}

	if data.ConfirmPassword != data.Password {
		return Fail(ctx, fiber.StatusBadRequest, "password and confirm password mismatch")
	}

	u, err := h.svc.RegisterUser(data)
	if err != nil {
		return handleError(ctx, err)
	}

	return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
}

func (h *UserHandler) Login(ctx *fiber.Ctx) error {
	var data dto.LoginPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}

	u, access, refresh, err := h.svc.Login(data)
	if err != nil {
		return handleError(ctx, err)
	}

	h.SetAuthCookies(ctx, access, refresh)

	redirectURL := "/"
	if u.Role == "admin" {
		redirectURL = "/admin"
	}

	response := fiber.Map{
		"user":         u,
		"redirect_url": redirectURL,
	}

	return Success(ctx, fiber.StatusOK, h.msg.LoginSuccess(), response, nil)
}

func (h *UserHandler) Refresh(ctx *fiber.Ctx) error {
	token := ctx.Cookies(configs.JWTRefreshKey)

	if token == "" {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrInvalidToken.Error())
	}

	access, refresh, err := h.svc.Refresh(token)
	if err != nil {
		h.ClearAuthCookies(ctx)
		return handleError(ctx, err)
	}
	h.SetAuthCookies(ctx, access, refresh)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) Logout(ctx *fiber.Ctx) error {
	h.ClearAuthCookies(ctx)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) Me(ctx *fiber.Ctx) error {
	user := GetUserFromLocals(ctx)
	if user == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	u, err := h.svc.GetUser(user.ID)
	if err != nil {
		return handleError(ctx, err)
	}

	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(user.ID), u, nil)
}

func (h *UserHandler) GetAllUsers(ctx *fiber.Ctx) error {
	params, err := ParseQueryParam[dto.QueryParamBase](ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	users, meta, err := h.svc.GetAllUsers(*params)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(uuid.Nil), users, meta)
}

func (h *UserHandler) GetUserByID(ctx *fiber.Ctx) error {
	id, err := ParseIDQueryParam(ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	actor := GetUserFromLocals(ctx)
	if actor == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	if actor.Role != "admin" && actor.ID != id {
		return Fail(ctx, fiber.StatusForbidden, models.ErrForbidden.Error())
	}
	u, err := h.svc.GetUser(id)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(id), u, nil)
}

func (h *UserHandler) UpdateUser(ctx *fiber.Ctx) error {
	id, err := ParseIDQueryParam(ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	actor := GetUserFromLocals(ctx)
	if actor == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	var data dto.UpdateUserPayload
	if err := parseBody(ctx, &data); err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
	u, err := h.svc.UpdateUser(id, actor, data)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.UpdateSuccess(id), u, nil)
}

func (h *UserHandler) DeleteUser(ctx *fiber.Ctx) error {
	id, err := ParseIDQueryParam(ctx)
	if err != nil {
		return handleError(ctx, err)
	}
	actor := GetUserFromLocals(ctx)
	if actor == nil {
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
	}
	u, err := h.svc.DeleteUser(id, actor)
	if err != nil {
		return handleError(ctx, err)
	}
	if actor.ID == id {
		h.ClearAuthCookies(ctx)
	}
	return Success(ctx, fiber.StatusOK, h.msg.DeleteSuccess(id), u, nil)
}
