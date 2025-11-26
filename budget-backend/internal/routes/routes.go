package routes

import (
    "budget-backend/internal/controller"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, userCtrl *controller.UserController) {
    api := app.Group("/api")
    api.Post("/register", userCtrl.Register)
}

