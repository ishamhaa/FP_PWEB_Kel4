package main

import (
	"log"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/routes"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/database"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/integrations"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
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

	app.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"status":  fiber.StatusTooManyRequests,
				"message": "too many requests, please try again later",
			})
		},
	}))

	app.Use(helmet.New(helmet.Config{
		CrossOriginEmbedderPolicy: "unsafe-none",
		ContentSecurityPolicy: "" +
			"default-src 'self'; " +
			"script-src 'self' 'unsafe-eval' https://cdn.tailwindcss.com https://cdn.jsdelivr.net https://app.sandbox.midtrans.com; " +
			"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
			"font-src 'self' https://fonts.gstatic.com; " +
			"img-src 'self' https: data:; " +
			"connect-src 'self' https://app.sandbox.midtrans.com https://cdn.jsdelivr.net; " +
			"frame-src https://app.sandbox.midtrans.com; " +
			"form-action 'self' https://app.sandbox.midtrans.com; " +
			"base-uri 'self'",
	}))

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

	// Static assets
	app.Static("/static", "./frontend/static")
	app.Static("/images", "./frontend/public/images")
	app.Static("/favicon.ico", "./frontend/public/favicon.ico")

	db := database.Connect(cfg)

	// User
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

	// Payments
	pr := repositories.NewPaymentRepo(db)
	pm := integrations.NewPaymentMidtrans(pr)
	ms := integrations.NewMidtransService(cfg, pm)
	ps := services.NewPaymentService(pr, ms)
	ph := handlers.NewPaymentHandler(ps, "payments", ms)

	// Check-in
	cir := repositories.NewCheckInRepo(db)
	cis := services.NewCheckInService(cir, rr, pr)
	cih := handlers.NewCheckInHandler(cis, "check-in")

	// Check-out
	cor := repositories.NewCheckOutRepo(db)
	cos := services.NewCheckOutService(cor)
	coh := handlers.NewCheckOutHandler(cos, "check-out")
	wh := handlers.NewWeatherHandler()
	routes.RegisterViewRoutes(app, cfg, us, uh)
	routes.RegisterAPIRoutes(app, uh, rh, ch, ph, cih, coh, wh, us, cfg)

	log.Printf("%s is running at http://%s", cfg.App.Name, cfg.App.Address())
	log.Fatal(app.Listen(cfg.App.Address()))
}
