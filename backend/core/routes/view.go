
package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/middlewares"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

var (
	Layout       = "layouts/main"
	Auth         = "pages/auth"
	Home         = "pages/home"
	Admin        = "pages/admin"
	Account      = "pages/account"
	Reservations = "pages/reservations"
)

func RegisterViewRoutes(
	r fiber.Router,
	cfg *configs.Config,
	userService *services.UserService,
	userHandler *handlers.UserHandler,
) {
	fe := r.Group("/", middlewares.SetUserData(userService, cfg))
	{
		// API Playground
		fe.Get("/api-playground", func(c *fiber.Ctx) error {
			return c.Render(
				"playground/api",
				handlers.RenderData(c, "Api | Playground"),
			)
		})

		// Home
		fe.Get("/", func(c *fiber.Ctx) error {
			return c.Render(
				Home+"/index",
				handlers.RenderData(c, "CheckInly | Hotel Butik di Jakarta Pusat"),
				Layout,
			)
		})

		// Login
		fe.Get(
			"/login",
			middlewares.RedirectIfAuthed(userHandler, userService, cfg),
			func(c *fiber.Ctx) error {
				return c.Render(
					Auth+"/login",
					handlers.RenderData(c, "Masuk | CheckInly"),
					Layout,
				)
			},
		)

		// Register
		fe.Get("/register", func(c *fiber.Ctx) error {
			return c.Render(
				Auth+"/register",
				handlers.RenderData(c, "Buat Akun | CheckInly"),
				Layout,
			)
		})

		// My Account
		fe.Get("/my-account", func(c *fiber.Ctx) error {
			if handlers.GetUserFromLocals(c) == nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}

			return c.Render(
				Account+"/index",
				handlers.RenderData(c, "Akun Saya | CheckInly"),
				Layout,
			)
		})

		// My Reservations
		fe.Get("/my-reservation", func(c *fiber.Ctx) error {
			if handlers.GetUserFromLocals(c) == nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}

			return c.Render(
				Reservations+"/index",
				handlers.RenderData(c, "Reservasi Saya | CheckInly"),
				Layout,
			)
		})

		// Redirect old reservation URL
		fe.Get("/rooms/reserved", func(c *fiber.Ctx) error {
			if handlers.GetUserFromLocals(c) == nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}

			return c.Redirect("/my-reservation", fiber.StatusSeeOther)
		})

		// My Check-In Detail
		fe.Get("/my-check-ins/:id", func(c *fiber.Ctx) error {
			if handlers.GetUserFromLocals(c) == nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}

			data := handlers.RenderData(c, "Detail Reservasi | CheckInly")
			data["CheckInID"] = c.Params("id")

			return c.Render(
				Reservations+"/check-in-detail",
				data,
				Layout,
			)
		})

		// My Check-Out Detail
		fe.Get("/my-check-outs/:id", func(c *fiber.Ctx) error {
			if handlers.GetUserFromLocals(c) == nil {
				return c.Redirect("/login", fiber.StatusSeeOther)
			}

			data := handlers.RenderData(c, "Detail Check-Out | CheckInly")
			data["CheckOutID"] = c.Params("id")

			return c.Render(
				Reservations+"/check-out-detail",
				data,
				Layout,
			)
		})

		// Admin Dashboard
		fe.Get(
			"/admin",
			middlewares.AdminOnly(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Render(
					Admin+"/index",
					handlers.RenderData(c, "Dashboard Admin | CheckInly"),
					Layout,
				)
			},
		)

		// Halaman Tambah Pengguna
		fe.Get(
			"/admin/user/new",
			middlewares.AdminOnly(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Pengguna | CheckInly")
				data["FormMode"] = "create"
				data["EntityID"] = ""

				return c.Render(
					Admin+"/user-form",
					data,
					Layout,
				)
			},
		)

		// Halaman Edit Pengguna
		fe.Get(
			"/admin/user/:id/edit",
			middlewares.AdminOnly(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				id, err := uuid.Parse(c.Params("id"))
				if err != nil {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				_, err = userService.GetUser(id)
				if err != nil {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				data := handlers.RenderData(c, "Edit Pengguna | CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = id.String()

				return c.Render(
					Admin+"/user-form",
					data,
					Layout,
				)
			},
		)
	}
}
