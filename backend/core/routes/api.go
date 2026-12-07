package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/gofiber/fiber/v2"
)

var URLV1 string = "/api/v1"

func RegisterAPIRoutes(router fiber.Router, uh *handlers.UserHandler) {
	v1 := router.Group(URLV1)
	{
		v1.Post("/auth/login", uh.Login)
		v1.Post("/auth/register", uh.Register)
		v1.Post("/auth/logout", uh.Logout)
	}
}
