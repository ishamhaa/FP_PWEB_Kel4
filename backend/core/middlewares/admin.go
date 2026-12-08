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
		token := c.Cookies(configs.JWTAccessKey)

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")

		if err != nil {
			refreshToken := c.Cookies(configs.JWTRefreshKey)

			if refreshToken == "" {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}
			err = userHandler.Refresh(c)

			if err != nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}

			newToken := c.Cookies(configs.JWTAccessKey)

			claims, err = utils.ParseJWT(newToken, cfg.Jwt.AccessSecret, "access")

			if err != nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}
		}

		user, err := userService.GetUser(claims.UserID)

		if err != nil || user == nil {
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
		token := c.Cookies(configs.JWTAccessKey)
		if token == "" {
			return handlers.Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
		}

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
		if err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}

		user, err := userService.GetUser(claims.UserID)
		if err != nil || user == nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}

		if user.Role != "admin" {
			return handlers.Fail(c, fiber.StatusUnauthorized, models.ErrNotAdmin.Error())
		}
		return c.Next()
	}
}
