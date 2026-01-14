package handlers

import "github.com/gofiber/fiber/v2"

func HandleIndex(c *fiber.Ctx) error {
	return c.Render("views/index", fiber.Map{
		"Title": "Go + HTMX + Pico",
	}, "views/layout")
}

func HandleClick(c *fiber.Ctx) error {
	// HTMX often expects a partial snippet of HTML, not a full page
	return c.SendString("<p>✅ HTMX successfully called the Go backend!</p>")
}
