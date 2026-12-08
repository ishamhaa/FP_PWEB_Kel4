package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/middlewares"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/services"
	"github.com/gofiber/fiber/v2"
)

var URLV1 string = "/api/v1"

func RegisterAPIRoutes(router fiber.Router, uh *handlers.UserHandler, rh *handlers.RoomHandler, us *services.UserService, cfg *configs.Config) {
	v1 := router.Group(URLV1)
	{
		// auth
		v1.Post("/auth/login", uh.Login)
		v1.Post("/auth/register", uh.Register)
		v1.Post("/auth/register-admin", middlewares.ApiRequireAdmin(us, cfg), uh.RegisterByAdmin)
		v1.Post("/auth/logout", middlewares.ApiRequireLogin(us, cfg), uh.Logout)
		v1.Post("/auth/me", middlewares.ApiRequireLogin(us, cfg), uh.Me)
		v1.Post("/auth/refresh", uh.Refresh)

		// rooms
		// TODO
		v1.Get("/rooms", rh.GetAllRoom)
		v1.Get("/rooms/:id", rh.GetRoomByID)

		//
	}
}
