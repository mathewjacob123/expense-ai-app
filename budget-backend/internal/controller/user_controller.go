package controller

import (
	"budget-backend/internal/domain"
	"budget-backend/internal/dto"
	"budget-backend/internal/usecase"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserController struct {
	uc usecase.UserUsecase
}

func NewUserController(uc usecase.UserUsecase) *UserController {
	return &UserController{uc}
}

// Register Handler
func (h *UserController) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest

	// Parse request JSON
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "invalid request body",
		})
	}

	// Convert DTO → Domain model WITH ObjectID + CreatedAt
	user := &domain.User{
		ID:        primitive.NewObjectID(),
		Name:      req.Name,
		Email:     req.Email,
		Password:  req.Password,
		CreatedAt: time.Now(),
	}

	// Register usecase
	if err := h.uc.Register(c.Context(), user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "user registered successfully",
	})
}

// Login Handler
func (h *UserController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest

	// Parse login request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "invalid request body",
		})
	}

	// Login usecase
	token, user, err := h.uc.LoginWithToken(c.Context(), req.Email, req.Password)

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"message": "invalid email or password",
		})
	}

	// Return user (JWT will be added later)
	return c.JSON(fiber.Map{
    "success": true,
    "message": "login successful",
    "token": token,
    "user": fiber.Map{
        "id":    user.ID.Hex(),
        "name":  user.Name,
        "email": user.Email,
    },
})

}
