package main

import (
	"embed"
	"log"
	"net/http"
  "fibar/handlers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/template/html/v2"
)

//go:embed views
var viewsFS embed.FS

//go:embed static
var staticFS embed.FS

func main() {
	// Initialize standard Go html template engine
	engine := html.NewFileSystem(http.FS(viewsFS), ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// Serve static files from the embedded FS
	app.Use("/static", filesystem.New(filesystem.Config{
		Root: http.FS(staticFS),
	}))

	// Routes
	app.Get("/", handlers.HandleIndex)
	app.Post("/clicked", handlers.HandleClick)

	log.Fatal(app.Listen(":3000"))
}
