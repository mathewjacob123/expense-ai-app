package main

import (
    "budget-backend/internal/config"
    "budget-backend/internal/controller"
    "budget-backend/internal/repository"
    "budget-backend/internal/routes"
    "budget-backend/internal/server"
    "budget-backend/internal/usecase"
    "log"
)

func main() {
    // 1. Load configuration from .env
    cfg := config.LoadConfig()

    // 2. Connect to MongoDB
    db := config.ConnectMongo(cfg)

    // 3. Get collection
    userCol := db.Collection("users")

    // 4. Initialize repository, usecase, and controller
    userRepo := repository.NewUserRepository(userCol)
    userUC := usecase.NewUserUsecase(userRepo, cfg.JWTSecret) // Pass JWT secret here
    userCtrl := controller.NewUserController(userUC)

    // 5. Create Fiber server
    app := server.NewFiberServer()

    // 6. Setup routes
    routes.SetupRoutes(app, userCtrl, cfg.JWTSecret)


    // 7. Start server
    log.Printf("Server running on port %s", cfg.Port)
    if err := app.Listen(":" + cfg.Port); err != nil {
        log.Fatal(err)
    }
}
