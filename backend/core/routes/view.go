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
	Rooms        = "pages/rooms"
	Reservations = "pages/reservations"
	Account      = "pages/account"
	Admin        = "pages/admin"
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

		// Public
		fe.Get("/", func(c *fiber.Ctx) error {
			return c.Render(
				Home+"/index",
				handlers.RenderData(c, "CheckInly | Hotel Butik di Jakarta Pusat"),
				Layout,
			)
		})

		fe.Get("/rooms", func(c *fiber.Ctx) error {
			return c.Render(
				Rooms+"/index",
				handlers.RenderData(c, "Daftar Kamar | CheckInly"),
				Layout,
			)
		})

		fe.Get("/rooms/reserved",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Redirect("/my-reservation", fiber.StatusSeeOther)
			},
		)

		fe.Get("/rooms/:id", func(c *fiber.Ctx) error {
			data := handlers.RenderData(c, "Detail Kamar | CheckInly")
			data["RoomID"] = c.Params("id")
			return c.Render(Rooms+"/detail", data, Layout)
		})

		fe.Get("/login",
			middlewares.RedirectIfAuthed(userHandler, userService, cfg),
			func(c *fiber.Ctx) error {
				return c.Render(
					Auth+"/login",
					handlers.RenderData(c, "Masuk | CheckInly"),
					Layout,
				)
			},
		)

		fe.Get("/register",
			middlewares.RedirectIfAuthed(userHandler, userService, cfg),
			func(c *fiber.Ctx) error {
				return c.Render(
					Auth+"/register",
					handlers.RenderData(c, "Buat Akun | CheckInly"),
					Layout,
				)
			},
		)

		// Protected (Require Login)
		fe.Get("/rooms/:id/check-in",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Form Pemesanan | CheckInly")
				data["RoomID"] = c.Params("id")
				return c.Render(Rooms+"/check-in", data, Layout)
			},
		)

		fe.Get("/my-reservation",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Render(
					Reservations+"/index",
					handlers.RenderData(c, "Reservasi Saya | CheckInly"),
					Layout,
				)
			},
		)

		fe.Get("/my-check-ins/:id",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Detail Reservasi | CheckInly")
				data["CheckInID"] = c.Params("id")
				return c.Render(Reservations+"/check-in-detail", data, Layout)
			},
		)

		fe.Get("/my-check-outs/:id",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Detail Check-Out | CheckInly")
				data["CheckOutID"] = c.Params("id")
				return c.Render(Reservations+"/check-out-detail", data, Layout)
			},
		)

		fe.Get("/my-account",
			middlewares.RequireLogin(userService, cfg, userHandler),
			func(c *fiber.Ctx) error {
				return c.Render(
					Account+"/index",
					handlers.RenderData(c, "Akun Saya | CheckInly"),
					Layout,
				)
			},
		)

		// Admin only
		admin := fe.Group("/admin", middlewares.AdminOnly(userService, cfg, userHandler))
		{
			admin.Get("/", func(c *fiber.Ctx) error {
				return c.Render(
					Admin+"/index",
					handlers.RenderData(c, "Dashboard Admin | CheckInly"),
					Layout,
				)
			})
			admin.Get("/room/new", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Kamar | Admin CheckInly")
				data["FormMode"] = "create"
				return c.Render(Admin+"/room-form", data, Layout)
			})
			admin.Get("/room/:id/edit", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Edit Kamar | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/room-form", data, Layout)
			})
			admin.Get("/category/new", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Kategori | Admin CheckInly")
				data["FormMode"] = "create"
				return c.Render(Admin+"/category-form", data, Layout)
			})
			admin.Get("/category/:id/edit", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Edit Kategori | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/category-form", data, Layout)
			})
			admin.Get("/user/new", func(c *fiber.Ctx) error {
				data := handlers.RenderData(c, "Tambah Pengguna | Admin CheckInly")
				data["FormMode"] = "create"
				return c.Render(Admin+"/user-form", data, Layout)
			})
			admin.Get("/user/:id/edit", func(c *fiber.Ctx) error {
				id, err := uuid.Parse(c.Params("id"))
				if err != nil {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				target, err := userService.GetUser(id)
				if err != nil || target == nil {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				actor := handlers.GetUserFromLocals(c)
				if target.Role == "user" || (target.Role == "admin" && (actor == nil || target.ID != actor.ID)) {
					return c.Redirect("/admin#users", fiber.StatusSeeOther)
				}

				data := handlers.RenderData(c, "Edit Pengguna | Admin CheckInly")
				data["FormMode"] = "edit"
				data["EntityID"] = c.Params("id")
				return c.Render(Admin+"/user-form", data, Layout)
			})
		}
	}
}
