package middlewares

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func AdminOnly(
	userService *services.UserService,
	cfg *configs.Config,
	userHandler *handlers.UserHandler,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user := resolveWebUser(c, userHandler, userService, cfg)
		if user == nil {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}
		if user.Role != "admin" {
			return c.Redirect(utils.GetReferer(c), fiber.StatusSeeOther)
		}
		return c.Next()
	}
}

func ApiRequireAdmin(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := authenticateAPI(c, userService, cfg)
		if err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}
		if user.Role != "admin" {
			return handlers.Fail(c, fiber.StatusForbidden, models.ErrNotAdmin.Error())
		}
		return c.Next()
	}
}
