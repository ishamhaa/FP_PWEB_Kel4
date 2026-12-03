package routes

import "github.com/gofiber/fiber/v2"

var URLV1 string = "/api/v1"

func RegisterAPIV1Routes(router fiber.Router) {
	router.Post(URLV1+"/auth/login", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "Fitur login belum diimplementasikan.",
		})
	})

	router.Post(URLV1+"/auth/register", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"message": "Fitur registrasi belum diimplementasikan.",
		})
	})
}
