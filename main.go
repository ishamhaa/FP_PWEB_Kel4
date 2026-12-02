package main

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	// Template files are located in frontend/view and use the .html extension.
	views := html.New("./frontend/view", ".html")
	views.Reload(cfg.App.Debug) // convenient during local development
	views.Debug(cfg.App.Debug)

	app := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
		Views:   views,
	})

	// Static assets are served separately from the HTML templates.
	app.Static("/static", "./frontend/static")
	app.Static("/images", "./frontend/public/images")

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", func(c *fiber.Ctx) error {
		return c.Render("pages/auth/login", fiber.Map{
			"Title": "Masuk | Hotelku",
		}, "layouts/main")
	})

	app.Get("/register", func(c *fiber.Ctx) error {
		return c.Render("pages/auth/register", fiber.Map{
			"Title": "Buat Akun | Hotelku",
		}, "layouts/main")
	})

	// Placeholder endpoints: UI sudah tersedia, tetapi autentikasi belum dihubungkan
	// ke service, repository, maupun database.
	app.Post("/auth/login", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "Fitur login belum diimplementasikan.",
		})
	})

	app.Post("/auth/register", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "Fitur registrasi belum diimplementasikan.",
		})
	})

	log.Printf("%s is running at http://%s", cfg.App.Name, cfg.App.Address())
	log.Fatal(app.Listen(cfg.App.Address()))
}
