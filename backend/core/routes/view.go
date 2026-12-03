package routes

import "github.com/gofiber/fiber/v2"

var (
	Layout = "layouts/main"
	Auth   = "pages/auth"
)

func RegisterViewRoutes(r fiber.Router) {
	r.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login", fiber.StatusSeeOther)
	})

	r.Get("/login", func(c *fiber.Ctx) error {
		return c.Render(Auth+"/login", fiber.Map{
			"Title": "Masuk | Hotelku",
		}, Layout)
	})

	r.Get("/register", func(c *fiber.Ctx) error {
		return c.Render(Auth+"/register", fiber.Map{
			"Title": "Buat Akun | Hotelku",
		}, Layout)
	})
}
