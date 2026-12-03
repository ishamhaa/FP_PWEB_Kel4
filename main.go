package main

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/routes"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	views := html.New("./frontend/view", ".html")
	views.Reload(cfg.App.Debug)
	views.Debug(cfg.App.Debug)
	app := fiber.New(fiber.Config{
		AppName: cfg.App.Name,
		Views:   views,
	})

	// Static assets are served separately from the HTML templates.
	app.Static("/static", "./frontend/static")
	app.Static("/images", "./frontend/public/images")

	routes.RegisterViewRoutes(app)
	routes.RegisterAPIV1Routes(app)

	log.Printf("%s is running at http://%s", cfg.App.Name, cfg.App.Address())
	log.Fatal(app.Listen(cfg.App.Address()))
}
