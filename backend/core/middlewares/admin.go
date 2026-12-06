package middlewares

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func AdminOnly(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Cookies(configs.JWTAccessKey)
		if token == "" {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
		if err != nil {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}

		user, err := userService.GetUser(claims.UserID)
		if err != nil || user == nil {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}

		if user.Role != "admin" {
			return c.Redirect("/", fiber.StatusSeeOther)
		}

		c.Locals(configs.CtxUserKey, user)

		return c.Next()
	}
}
