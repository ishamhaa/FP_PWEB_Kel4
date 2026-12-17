package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/middlewares"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
)

var URLV1 string = "/api/v1"

func RegisterAPIRoutes(
	router fiber.Router,
	uh *handlers.UserHandler,
	rh *handlers.RoomHandler,
	ch *handlers.CategoryHandler,
	ph *handlers.PaymentHandler,
	cih *handlers.CheckInHandler,
	coh *handlers.CheckOutHandler,
	wh *handlers.WeatherHandler,
	us *services.UserService,
	cfg *configs.Config,
) {
	v1 := router.Group(URLV1, middlewares.ApiRateLimiter())
	{
		// auth
		v1.Post("/auth/login", middlewares.AuthRateLimiter(), uh.Login)
		v1.Post("/auth/register", middlewares.AuthRateLimiter(), uh.Register)
		v1.Post("/auth/register-admin", middlewares.ApiRequireAdmin(us, cfg), uh.RegisterByAdmin)
		v1.Post("/auth/logout", middlewares.ApiRequireLogin(us, cfg), uh.Logout)
		v1.Get("/auth/me", middlewares.ApiRequireLogin(us, cfg), uh.Me)
		v1.Post("/auth/me", middlewares.ApiRequireLogin(us, cfg), uh.Me)
		v1.Get("/auth/refresh", uh.Refresh)
		v1.Post("/auth/refresh", uh.Refresh)

		// users
		v1.Get("/users", middlewares.ApiRequireAdmin(us, cfg), uh.GetAllUsers)
		v1.Get("/users/:id", middlewares.ApiRequireLogin(us, cfg), uh.GetUserByID)
		v1.Put("/users/:id", middlewares.ApiRequireLogin(us, cfg), uh.UpdateUser)
		v1.Delete("/users/:id", middlewares.ApiRequireLogin(us, cfg), uh.DeleteUser)

		// rooms
		v1.Get("/rooms", rh.GetAllRoom)
		v1.Get("/rooms/:id", rh.GetRoomByID)
		v1.Post("/rooms", middlewares.ApiRequireAdmin(us, cfg), rh.NewRoom)
		v1.Put("/rooms/:id", middlewares.ApiRequireAdmin(us, cfg), rh.UpdateRoom)
		v1.Delete("/rooms/:id", middlewares.ApiRequireAdmin(us, cfg), rh.DeleteRoom)

		// Categories
		v1.Get("/categories", ch.GetAllCategory)
		v1.Get("/categories/:id", ch.GetCategoryByID)
		v1.Post("/categories", middlewares.ApiRequireAdmin(us, cfg), ch.NewCategory)
		v1.Put("/categories/:id", middlewares.ApiRequireAdmin(us, cfg), ch.UpdateCategory)
		v1.Delete("/categories/:id", middlewares.ApiRequireAdmin(us, cfg), ch.DeleteCategory)

		// Weather
		v1.Get("/weather", wh.GetWeather)

		// Payments
		v1.Get("/payments", middlewares.ApiRequireAdmin(us, cfg), ph.GetAllPayment)
		v1.Get("/payments/:id", middlewares.ApiRequireAdmin(us, cfg), ph.GetPaymentByID)
		v1.Post("/payments", middlewares.ApiRequireUser(us, cfg), ph.NewPayment)
		v1.Delete("/payments/:id", middlewares.ApiRequireAdmin(us, cfg), ph.DeletePayment)

		// Check-in
		v1.Get("/my-check-ins", middlewares.ApiRequireUser(us, cfg), cih.GetMyCheckIn)
		v1.Get("/my-check-ins/:id", middlewares.ApiRequireUser(us, cfg), cih.GetMyCheckInByID)
		v1.Post("/my-check-ins", middlewares.ApiRequireUser(us, cfg), cih.NewCheckIn)
		v1.Post("/check-ins", middlewares.ApiRequireUser(us, cfg), cih.NewCheckIn)
		v1.Get("/check-ins", middlewares.ApiRequireAdmin(us, cfg), cih.GetAllCheckIn)
		v1.Get("/check-ins/:id", middlewares.ApiRequireAdmin(us, cfg), cih.GetCheckInByID)
		v1.Delete("/check-ins/:id", middlewares.ApiRequireAdmin(us, cfg), cih.DeleteCheckIn)

		// check-out
		v1.Post("/check-outs", middlewares.ApiRequireLogin(us, cfg), coh.NewCheckOut)
		v1.Get("/my-check-outs", middlewares.ApiRequireUser(us, cfg), coh.GetMyCheckOut)
		v1.Get("/my-check-outs/:id", middlewares.ApiRequireUser(us, cfg), coh.GetMyCheckOutByID)
		v1.Get("/check-outs", middlewares.ApiRequireAdmin(us, cfg), coh.GetAllCheckOut)
		v1.Get("/check-outs/:id", middlewares.ApiRequireAdmin(us, cfg), coh.GetCheckOutByID)
		v1.Delete("/check-outs/:id", middlewares.ApiRequireAdmin(us, cfg), coh.DeleteCheckOut)

		// midtrans
		v1.Post("/midtrans/notify", ph.MidtransNotification)
	}
}
