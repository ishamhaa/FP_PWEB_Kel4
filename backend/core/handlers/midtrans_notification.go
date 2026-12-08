package handlers

import (
	"fmt"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/integrations"
	"github.com/gofiber/fiber/v2"
)

func (h *PaymentHandler) MidtransNotification(c *fiber.Ctx) error {
	var notification integrations.MidtransNotification

	if err := c.BodyParser(&notification); err != nil {
		return Fail(c, fiber.StatusBadRequest, "invalid notification payload")
	}

	if err := h.midtrans.VerifyPayment(c, notification); err != nil {
		return handleError(c, err)
	}

	fmt.Println("Berhasil update data menjadi success")
	return c.SendStatus(fiber.StatusOK)
}
