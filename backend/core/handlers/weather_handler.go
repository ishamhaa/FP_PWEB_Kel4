package handlers

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/integrations"
	"github.com/gofiber/fiber/v2"
)

type WeatherHandler struct{}

func NewWeatherHandler() *WeatherHandler {
	return &WeatherHandler{}
}

// Koordinat Jakarta Pusat, sesuai alamat hotel di landing page.
const hotelLatitude = -6.1944
const hotelLongitude = 106.8229

func (h *WeatherHandler) GetWeather(c *fiber.Ctx) error {
	weather, err := integrations.GetCurrentWeather(hotelLatitude, hotelLongitude)
	if err != nil {
		return handleError(c, err)
	}
	return Success(c, fiber.StatusOK, "fetched weather successfully", weather, nil)
}
