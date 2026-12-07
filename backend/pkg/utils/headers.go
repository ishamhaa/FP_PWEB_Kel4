package utils

import (
	"net/url"

	"github.com/gofiber/fiber/v2"
)

func GetReferer(c *fiber.Ctx) string {
	referer := c.Get("Referer")
	if referer == "" {
		return "/"
	}
	parsed, err := url.Parse(referer)
	if err != nil || parsed.Host != c.Hostname() {
		return "/"
	}
	return parsed.RequestURI()
}
