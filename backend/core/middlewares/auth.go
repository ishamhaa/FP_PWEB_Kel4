
package middlewares

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func RedirectIfAuthed(
	userHandler *handlers.UserHandler,
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Cookies(configs.JWTAccessKey)

		if token != "" {
			claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")

			if err == nil {
				user, err := userService.GetUser(claims.UserID)

				if err == nil && user != nil {
					return c.Redirect(utils.GetReferer(c), fiber.StatusSeeOther)
				}
			}
		}

		refreshToken := c.Cookies(configs.JWTRefreshKey)

		if refreshToken == "" {
			return c.Next()
		}

		if err := userHandler.Refresh(c); err != nil {
			return c.Next()
		}

		newToken := c.Cookies(configs.JWTAccessKey)

		claims, err := utils.ParseJWT(
			newToken,
			cfg.Jwt.AccessSecret,
			"access",
		)

		if err != nil {
			return c.Next()
		}

		user, err := userService.GetUser(claims.UserID)

		if err != nil || user == nil {
			return c.Next()
		}

		return c.Redirect(utils.GetReferer(c), fiber.StatusSeeOther)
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

func ApiRequireLogin(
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
			return handlers.Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
		}

		c.Locals(configs.CtxUserKey, user)

		return c.Next()
	}
}

func ApiRequireUser(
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
			return handlers.Fail(c, fiber.StatusUnauthorized, models.ErrNotLogin.Error())
		}

		if user.Role != "user" {
			return handlers.Fail(c, fiber.StatusUnauthorized, models.ErrNotUser.Error())
		}

		c.Locals(configs.CtxUserKey, user)

		return c.Next()
	}
}
