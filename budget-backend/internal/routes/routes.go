package routes

import (
	"budget-backend/internal/controller"
	"budget-backend/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, userCtrl *controller.UserController, jwtSecret string) {
	api := app.Group("/api")

	// Public routes
	api.Post("/register", userCtrl.Register)
	api.Post("/login", userCtrl.Login)

	// Protected routes
	protected := api.Group("/", middleware.JWTMiddleware(jwtSecret))
	protected.Get("/profile", func(c *fiber.Ctx) error {
		userID := c.Locals("user_id")
		return c.JSON(fiber.Map{
			"message": "This is a protected route",
			"user_id": userID,
		})
	})
}
