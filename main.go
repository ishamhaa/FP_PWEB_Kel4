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
	// app.Use(helmet.New(helmet.Config{
	// 	XSSProtection:      "0",
	// 	ContentTypeNosniff: "nosniff",
	// 	XFrameOptions:      "DENY",
	// 	ReferrerPolicy:     "same-origin",
	// 	ContentSecurityPolicy: "default-src 'self'; " +
	// 		"script-src 'self' 'unsafe-inline' 'unsafe-eval' https://cdn.tailwindcss.com https://cdn.jsdelivr.net; " +
	// 		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	// 		"font-src 'self' https://fonts.gstatic.com; " +
	// 		"img-src 'self' data:; " +
	// 		"connect-src 'self'; " +
	// 		"frame-ancestors 'none'",
	// 	HSTSMaxAge: 31536000,
	// }))

	// turn off to test on bruno/postman
	// app.Use(csrf.New(csrf.Config{
	// 	KeyLookup:         "header:X-CSRF-Token",
	// 	CookieName:        "csrf_token",
	// 	CookieSameSite:    "Lax",
	// 	CookieSecure:      !cfg.App.Debug,
	// 	CookieHTTPOnly:    true, // csrf read from <meta>
	// 	CookieSessionOnly: true,
	// 	Expiration:        12 * time.Hour,
	// 	ContextKey:        configs.CtxCsrfKey, // token available at ctx.Locals("csrf")
	// }))

	// Static assets are served separately from the HTML templates.
	app.Static("/static", "./frontend/static")
	app.Static("/images", "./frontend/public/images")

	db := database.Connect(cfg)

	// user
	ur := repositories.NewUserRepo(db)
	us := services.NewUserService(ur, cfg)
	uh := handlers.NewUserHandler(us, !cfg.App.Debug, "user")

	// rooms
	rr := repositories.NewRoomRepo(db)
	rs := services.NewRoomService(rr)
	rh := handlers.NewRoomHandler(rs, "rooms")

	// categories
	cr := repositories.NewCategoryRepo(db)
	cs := services.NewCategoryService(cr)
	ch := handlers.NewCategoryHandler(cs, "categories")

	// payments
	pr := repositories.NewPaymentRepo(db)
	// midtrans
	pm := integrations.NewPaymentMidtrans(pr)
	ms := integrations.NewMidtransService(cfg, pm)
	ps := services.NewPaymentService(pr, ms)
	ph := handlers.NewPaymentHandler(ps, "payments", ms)

	// check-in
	cir := repositories.NewCheckInRepo(db)
	cis := services.NewCheckInService(cir)
	cih := handlers.NewCheckInHandler(cis, "check-in")

	routes.RegisterViewRoutes(app, cfg, us, uh)
	routes.RegisterAPIRoutes(app, uh, rh, ch, ph, cih, us, cfg)

	log.Printf("%s is running at http://%s", cfg.App.Name, cfg.App.Address())
	log.Fatal(app.Listen(cfg.App.Address()))
}
