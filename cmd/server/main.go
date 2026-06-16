package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/Bhanu280801/user-api/config"
	"github.com/Bhanu280801/user-api/db/sqlc"
	"github.com/Bhanu280801/user-api/internal/handler"
	"github.com/Bhanu280801/user-api/internal/logger"
	"github.com/Bhanu280801/user-api/internal/repository"
	"github.com/Bhanu280801/user-api/internal/routes"
	"github.com/Bhanu280801/user-api/internal/service"
)

func main() {
	// Initialize logger
	logger.Init()
	defer logger.Sync()

	// Load configuration
	cfg := config.LoadConfig()

	// Connect to database
	db, err := repository.NewPostgresDB(cfg)
	if err != nil {
		logger.Log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	logger.Log.Info("database connected successfully")

	// Initialize layers: SQLC queries → repository → service → handler
	queries := sqlc.New(db)
	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Setup Fiber app
	app := fiber.New(fiber.Config{
		AppName: "User API",
	})

	// Register routes and middleware
	routes.SetupRoutes(app, userHandler)

	// Determine port
	port := cfg.AppPort
	if port == "" {
		port = "3000"
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		logger.Log.Info("shutting down server...")
		if err := app.Shutdown(); err != nil {
			logger.Log.Error("server shutdown error", zap.Error(err))
		}
	}()

	// Start server
	logger.Log.Info("server starting", zap.String("port", port))
	if err := app.Listen(":" + port); err != nil {
		logger.Log.Fatal("server failed to start", zap.Error(err))
	}
}