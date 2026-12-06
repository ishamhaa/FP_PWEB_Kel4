package middlewares

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func RedirectIfAuthed(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Cookies(configs.JWTAccessKey)
		if token == "" {
			return c.Next()
		}

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
		if err != nil {
			c.ClearCookie(configs.JWTAccessKey)
			return c.Next()
		}

		user, err := userService.GetUser(claims.UserID)
		if err != nil || user == nil {
			return c.Next()
		}

		if user.Role != "admin" {
			return c.Redirect("/", fiber.StatusSeeOther)
		}

		return c.Redirect("/admin", fiber.StatusSeeOther)
	}
}
func SetUserData(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		log.Printf("[SetUserData] Middleware executed: %s", c.Path())

		token := c.Cookies(configs.JWTAccessKey)

		if token == "" {
			log.Printf("[SetUserData] JWT cookie not found: %s", configs.JWTAccessKey)
			return c.Next()
		}

		log.Printf("[SetUserData] JWT cookie found")

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
		if err != nil {
			log.Printf("[SetUserData] Parse JWT error: %v", err)
			c.ClearCookie(configs.JWTAccessKey)
			return c.Next()
		}

		user, err := userService.GetUser(claims.UserID)
		if err != nil || user == nil {
			log.Printf("[SetUserData] Get user error: %v", err)
			c.ClearCookie(configs.JWTAccessKey)
			return c.Next()
		}

		log.Printf("[SetUserData] Attached user: %s", user.Username)
		c.Locals(configs.CtxUserKey, user)
		return c.Next()
	}
}
