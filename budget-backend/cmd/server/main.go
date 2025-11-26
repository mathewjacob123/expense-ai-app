package main

import (
    "budget-backend/internal/config"
    "budget-backend/internal/controller"
    "budget-backend/internal/repository"
    "budget-backend/internal/routes"
    "budget-backend/internal/server"
    "budget-backend/internal/usecase"
)

func main() {
    // 1. Load config
    cfg := config.LoadConfig()

    // 2. Connect to Mongo using the config
    db := config.ConnectMongo(cfg)

    // 3. Get collection
    userCol := db.Collection("users")

    // 4. Initialize layer dependencies
    userRepo := repository.NewUserRepository(userCol)
    userUC := usecase.NewUserUsecase(userRepo)
    userCtrl := controller.NewUserController(userUC)

    // 5. Create Fiber app
    app := server.NewFiberServer()

    // 6. Register routes
    routes.SetupRoutes(app, userCtrl)

    // 7. Start server
    app.Listen(":" + cfg.Port)
}
