package main

import (
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/routes"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/database"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/integrations"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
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

	app.Use(recover.New())
	app.Use(logger.New())

	// Static assets
	app.Static("/static", "./frontend/static")
	app.Static("/images", "./frontend/public/images")
	app.Static("/favicon.ico", "./frontend/public/favicon.ico")

	db := database.Connect(cfg)

	// user
	ur := repositories.NewUserRepo(db)
	us := services.NewUserService(ur, cfg)
	uh := handlers.NewUserHandler(us, !cfg.App.Debug, "user")

	// categories
	cr := repositories.NewCategoryRepo(db)
	cs := services.NewCategoryService(cr)
	ch := handlers.NewCategoryHandler(cs, "categories")

	// rooms
	rr := repositories.NewRoomRepo(db)
	rs := services.NewRoomService(rr, cr)
	rh := handlers.NewRoomHandler(rs, "rooms")

	// payments
	pr := repositories.NewPaymentRepo(db)
	pm := integrations.NewPaymentMidtrans(pr)
	ms := integrations.NewMidtransService(cfg, pm)
	ps := services.NewPaymentService(pr, ms)
	ph := handlers.NewPaymentHandler(ps, "payments", ms)

	// check-in
	cir := repositories.NewCheckInRepo(db)
	cis := services.NewCheckInService(cir, rr, pr)
	cih := handlers.NewCheckInHandler(cis, "check-in")

	// check-out
	cor := repositories.NewCheckOutRepo(db)
	cos := services.NewCheckOutService(cor)
	coh := handlers.NewCheckOutHandler(cos, "check-out")

	routes.RegisterViewRoutes(app, cfg, us, uh)
	routes.RegisterAPIRoutes(app, uh, rh, ch, ph, cih, coh, us, cfg)

	log.Printf("%s is running at http://%s", cfg.App.Name, cfg.App.Address())
	log.Fatal(app.Listen(cfg.App.Address()))
}
