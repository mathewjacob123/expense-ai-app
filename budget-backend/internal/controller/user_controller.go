package controller

import (
    "context"
    "budget-backend/internal/domain"
    "budget-backend/internal/usecase"
    "github.com/gofiber/fiber/v2"
)

type UserController struct {
    uc usecase.UserUsecase
}

func NewUserController(uc usecase.UserUsecase) *UserController {
    return &UserController{uc}
}

func (c *UserController) Register(ctx *fiber.Ctx) error {
    var user domain.User

    if err := ctx.BodyParser(&user); err != nil {
        return ctx.Status(400).JSON(fiber.Map{"error": "Invalid body"})
    }

    err := c.uc.Register(context.Background(), &user)
    if err != nil {
        return ctx.Status(500).JSON(fiber.Map{"error": "Could not register"})
    }

    return ctx.JSON(fiber.Map{"message": "User registered"})
}
