package handlers

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var validate = validator.New()

func parseBody[T any](ctx *fiber.Ctx, out *T) error {
	err := ctx.BodyParser(out)
	if err != nil {
		return errors.New("Invalid body request")
	}
	err = validate.Struct(out)
	if err != nil {
		validationErrors := err.(validator.ValidationErrors)
		messages := make([]string, 0, len(validationErrors))
		for _, e := range validationErrors {
			var message string
			switch e.Tag() {
			case "required":
				message = e.Field() + " is required"
			case "min":
				message = e.Field() + " must be at least " + e.Param() + " characters"
			case "max":
				message = e.Field() + " must be at most " + e.Param() + " characters"
			default:
				message = e.Field() + " is invalid"
			}
			messages = append(messages, message)
		}
		return errors.New(strings.Join(messages, ", "))
	}
	return nil
}

func ParseIDQueryParam(ctx *fiber.Ctx) (uuid.UUID, error) {
	idStr := ctx.Params("id")
	parsed, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, models.ErrInvalidParams("id")
	}
	return parsed, nil
}

func ParseQueryParam[T any](c *fiber.Ctx) (*T, error) {
	var params T

	if err := c.QueryParser(&params); err != nil {
		return nil, err
	}

	fmt.Printf("Parsed params: %+v\n", params)

	return &params, nil
}

// to send Failed response in JSON
func Fail(ctx *fiber.Ctx, status int, msg string) error {
	return ctx.Status(status).JSON(dto.ErrorResponse{
		Success: false,
		Status:  status,
		Message: msg,
	})
}

// to send success response in JSON
func Success[T any](ctx *fiber.Ctx, status int, msg string, data T, meta *dto.MetaRepo) error {
	var metaResponse *dto.MetaResponse

	if meta != nil {
		metaResponse = &dto.MetaResponse{
			Limit:     meta.Limit,
			Page:      meta.Page,
			TotalRow:  meta.TotalRow,
			TotalPage: utils.CalcTotalPage(meta.TotalRow, meta.Limit),
			Query:     meta.Query,
		}
	}

	return ctx.Status(status).JSON(dto.SuccessResponse[T]{
		Success: true,
		Status:  status,
		Message: msg,
		Data:    data,
		Meta:    metaResponse,
	})
}

func handleError(ctx *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, models.ErrNotFound):
		return Fail(ctx, fiber.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrInvalidCredential):
		return Fail(ctx, fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, models.ErrDuplicate):
		return Fail(ctx, fiber.StatusConflict, err.Error())
	case errors.Is(err, models.ErrInUse):
		return Fail(ctx, fiber.StatusConflict, err.Error())
	case errors.Is(err, models.ErrInvalidParams("id")):
		return Fail(ctx, fiber.StatusBadRequest, err.Error())
	default:
		log.Printf("internal server error: %v", err)
		return Fail(ctx, fiber.StatusInternalServerError, "internal server error happened")
	}
}

func GetUserFromLocals(c *fiber.Ctx) *dto.UserServiceResponse {
	raw := c.Locals(configs.CtxUserKey)
	if raw == nil {
		return nil
	}
	user, ok := raw.(*dto.UserServiceResponse)
	if !ok {
		return nil
	}
	return user
}

func RenderData(c *fiber.Ctx, title string) fiber.Map {
	username := ""
	userId := ""
	userEmail := ""
	userNoTelp := ""
	userRole := ""
	isAuthed := false

	userData := GetUserFromLocals(c)
	if userData != nil {
		isAuthed = true
		username = userData.Username
		userId = userData.ID.String()
		userEmail = userData.Email
		userNoTelp = userData.NoTelp
		userRole = userData.Role
	}

	return fiber.Map{
		"Title":      title,
		"CSRFToken":  c.Locals(configs.CtxCsrfKey),
		"Username":   username,
		"UserID":     userId,
		"UserEmail":  userEmail,
		"UserNoTelp": userNoTelp,
		"UserRole":   userRole,
		"IsAuthed":   isAuthed,
	}
}
