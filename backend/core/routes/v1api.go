package routes

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/handlers"
	"github.com/gofiber/fiber/v2"
)

var URLV1 string = "/api/v1"

func RegisterAPIV1Routes(router fiber.Router, uh *handlers.UserHandler) {
	router.Post(URLV1+"/auth/login", uh.Login)
	router.Post(URLV1+"/auth/register", uh.Register)
	router.Post(URLV1+"/auth/logout", uh.Logout)
}
