package handlers

import (
	"fmt"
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

func (h *UserHandler) setAuthCookies(ctx *fiber.Ctx, access, refresh string) {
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

func (h *UserHandler) clearAuthCookies(ctx *fiber.Ctx) {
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
	err := parseBody(ctx, &data)
	if err != nil {
		return Fail(ctx, fiber.StatusUnprocessableEntity, err.Error())
	}
	if data.ConfirmPassword != data.Password {
		return Fail(ctx, fiber.StatusBadRequest, "password and confirm password mismatch")
	}
	u, err := h.svc.RegisterUser(dto.RegisterUserPayload{
		Username: data.Username,
		Email:    data.Email,
		Password: data.Password,
		Role:     "user",
	})
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusCreated, h.msg.CreateSuccess(), u, nil)
}

func (h *UserHandler) RegisterByAdmin(ctx *fiber.Ctx) error {
	var data dto.RegisterUserPayload
	err := parseBody(ctx, &data)
	if err != nil {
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

	h.setAuthCookies(ctx, access, refresh)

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

// POST /api/v1/auth/refresh
func (h *UserHandler) Refresh(ctx *fiber.Ctx) error {
	token := ctx.Cookies(configs.JWTRefreshKey)
	if token == "" {
		fmt.Println("Errror jwt gak valid")
		return Fail(ctx, fiber.StatusUnauthorized, models.ErrInvalidToken.Error())
	}
	access, refresh, err := h.svc.Refresh(token)
	if err != nil {
		h.clearAuthCookies(ctx)
		return handleError(ctx, err)
	}
	h.setAuthCookies(ctx, access, refresh)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) Logout(ctx *fiber.Ctx) error {
	h.clearAuthCookies(ctx)
	return ctx.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) Me(ctx *fiber.Ctx) error {
	userID := ctx.Locals(configs.CtxUserIDKey).(uuid.UUID)
	u, err := h.svc.GetUser(userID)
	if err != nil {
		return handleError(ctx, err)
	}
	return Success(ctx, fiber.StatusOK, h.msg.IndexSuccess(userID), u, nil)
}
