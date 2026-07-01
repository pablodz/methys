package handlers

import (
	"os"

	"github.com/gofiber/fiber/v3"
)

func HandleAuth(c fiber.Ctx) error {
	var v struct {
		Password string `json:"password"`
	}
	if err := c.Bind().Body(&v); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	password := os.Getenv("OPENCODE_SERVER_PASSWORD")
	if password == "" || v.Password == password {
		return c.JSON(fiber.Map{"ok": true, "token": password})
	}
	return c.Status(401).JSON(fiber.Map{"error": "invalid password"})
}
