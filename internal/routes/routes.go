package routes

import (
	"github.com/gofiber/fiber/v2"

	"github.com/Bhanu280801/user-api/internal/handler"
	"github.com/Bhanu280801/user-api/internal/middleware"
)

// SetupRoutes registers all middleware and API routes on the Fiber app.
func SetupRoutes(app *fiber.App, h *handler.UserHandler) {
	// Global middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())

	// User endpoints
	app.Post("/users", h.CreateUser)
	app.Get("/users", h.ListUsers)
	app.Get("/users/:id", h.GetUser)
	app.Put("/users/:id", h.UpdateUser)
	app.Delete("/users/:id", h.DeleteUser)
}
