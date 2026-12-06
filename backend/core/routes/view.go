package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/middlewares"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
)

var (
	Layout = "layouts/main"
	Auth   = "pages/auth"
)

func RegisterViewRoutes(
	r fiber.Router,
	cfg *configs.Config,
	userService *services.UserService,
) {
	// public
	r.Get("/", middlewares.SetUserData(userService, cfg), func(c *fiber.Ctx) error {
		return c.Render("pages/index", handlers.RenderData(c, "Hotelku"), Layout)
	})

	r.Get("/login",
		middlewares.RedirectIfAuthed(userService, cfg),
		func(c *fiber.Ctx) error {
			return c.Render(
				Auth+"/login",
				handlers.RenderData(c, "Masuk | Hotelku"),
				Layout,
			)
		},
	)

	r.Get("/register", middlewares.SetUserData(userService, cfg), func(c *fiber.Ctx) error {
		return c.Render(
			Auth+"/register",
			handlers.RenderData(c, "Buat Akun | Hotelku"),
			Layout,
		)
	})

	// admin only
	r.Get("/admin",
		middlewares.SetUserData(userService, cfg),
		middlewares.AdminOnly(userService, cfg),
		func(c *fiber.Ctx) error {
			return c.Render(
				"pages/admin",
				handlers.RenderData(c, "Dashboard | Hotelku"),
				Layout,
			)
		},
	)
}
