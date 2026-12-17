package middlewares

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

func resolveWebUser(
	c *fiber.Ctx,
	userHandler *handlers.UserHandler,
	userService *services.UserService,
	cfg *configs.Config,
) *dto.UserServiceResponse {
	if existing := handlers.GetUserFromLocals(c); existing != nil {
		return existing
	}

	token := c.Cookies(configs.JWTAccessKey)
	if token != "" {
		if claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access"); err == nil {
			if user, err := userService.GetUser(claims.UserID); err == nil && user != nil {
				c.Locals(configs.CtxUserKey, user)
				return user
			}
		}
	}

	refreshToken := c.Cookies(configs.JWTRefreshKey)
	if refreshToken == "" {
		return nil
	}

	access, refresh, err := userService.Refresh(refreshToken)
	if err != nil {
		userHandler.ClearAuthCookies(c)
		return nil
	}

	userHandler.SetAuthCookies(c, access, refresh)

	claims, err := utils.ParseJWT(access, cfg.Jwt.AccessSecret, "access")
	if err != nil {
		return nil
	}

	user, err := userService.GetUser(claims.UserID)
	if err != nil || user == nil {
		return nil
	}

	c.Locals(configs.CtxUserKey, user)
	return user
}

func RedirectIfAuthed(
	userHandler *handlers.UserHandler,
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if user := resolveWebUser(c, userHandler, userService, cfg); user != nil {
			return c.Redirect(utils.GetReferer(c), fiber.StatusSeeOther)
		}
		return c.Next()
	}
}

func RequireLogin(
	userService *services.UserService,
	cfg *configs.Config,
	userHandler *handlers.UserHandler,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if user := resolveWebUser(c, userHandler, userService, cfg); user == nil {
			return c.Redirect("/login", fiber.StatusSeeOther)
		}
		return c.Next()
	}
}

func SetUserData(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		snapURL := "https://app.sandbox.midtrans.com/snap/snap.js"
		if cfg.Midtrans.IsProdMidtransEnv {
			snapURL = "https://app.midtrans.com/snap/snap.js"
		}
		c.Locals("midtrans_client_key", cfg.Midtrans.MidtransClientKey)
		c.Locals("midtrans_snap_url", snapURL)

		token := c.Cookies(configs.JWTAccessKey)
		if token == "" {
			return c.Next()
		}

		claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
		if err != nil {
			log.Printf("[SetUserData] Parse JWT error: %v", err)
			return c.Next()
		}

		user, err := userService.GetUser(claims.UserID)
		if err != nil || user == nil {
			log.Printf("[SetUserData] Get user error: %v", err)
			return c.Next()
		}

		c.Locals(configs.CtxUserKey, user)

		return c.Next()
	}
}

func authenticateAPI(
	c *fiber.Ctx,
	userService *services.UserService,
	cfg *configs.Config,
) (*dto.UserServiceResponse, error) {
	token := c.Cookies(configs.JWTAccessKey)
	if token == "" {
		return nil, models.ErrNotLogin
	}

	claims, err := utils.ParseJWT(token, cfg.Jwt.AccessSecret, "access")
	if err != nil {
		return nil, models.ErrInvalidToken
	}

	user, err := userService.GetUser(claims.UserID)
	if err != nil || user == nil {
		return nil, models.ErrInvalidToken
	}

	c.Locals(configs.CtxUserKey, user)
	return user, nil
}

func ApiRequireLogin(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if _, err := authenticateAPI(c, userService, cfg); err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}
		return c.Next()
	}
}

func ApiRequireUser(
	userService *services.UserService,
	cfg *configs.Config,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, err := authenticateAPI(c, userService, cfg)
		if err != nil {
			return handlers.Fail(c, fiber.StatusUnauthorized, err.Error())
		}
		if user.Role != "user" {
			return handlers.Fail(c, fiber.StatusForbidden, models.ErrNotUser.Error())
		}

		c.Locals(configs.CtxUserKey, user)

		return c.Next()
	}
}
