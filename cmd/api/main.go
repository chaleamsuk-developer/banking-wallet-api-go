package main

import (
	"log"

	"go.uber.org/zap"

	"banking-wallet-api-v2/internal/config"
	"banking-wallet-api-v2/internal/database"
	"banking-wallet-api-v2/internal/handler"
	"banking-wallet-api-v2/internal/logger"
	"banking-wallet-api-v2/internal/middleware"
	"banking-wallet-api-v2/internal/model"
	"banking-wallet-api-v2/internal/repository"
	"banking-wallet-api-v2/internal/service"

	// Import generated Swagger documentation.
	_ "banking-wallet-api-v2/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Banking Wallet API
// @version 1.0
// @description REST API for managing bank accounts, deposits, withdrawals, transfers, and transaction history.
// @host localhost:8080
// @BasePath /
// @schemes http
func main() {

	// Load application configuration from environment variables.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Initialize application logger.
	appLogger, err := logger.New(cfg.AppEnv)
	if err != nil {
		log.Fatal(err)
	}
	defer appLogger.Sync()

	// Connect to PostgreSQL database.
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		appLogger.Fatal("database connection failed", zap.Error(err))
	}

	// Automatically create or update database tables.
	if err := db.AutoMigrate(
		&model.Account{},
		&model.LedgerEntry{},
	); err != nil {
		appLogger.Fatal("database migration failed", zap.Error(err))
	}

	// Initialize repository, service, and handler layers.
	repo := repository.NewWalletRepository(db)
	svc := service.NewWalletService(repo)
	h := handler.NewWalletHandler(svc, appLogger)

	// Create Gin router.
	router := gin.New()

	// Register middleware.
	router.Use(
		gin.Recovery(),
		middleware.RequestLogger(appLogger),
	)

	// Health check endpoint.
	router.GET("/health", h.Health)

	// Swagger documentation endpoint.
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	// Register API version 1 routes.
	api := router.Group("/api/v1")
	{
		api.POST("/accounts", h.CreateAccount)
		api.GET("/accounts/:id", h.GetAccount)
		api.POST("/accounts/:id/deposit", h.Deposit)
		api.POST("/accounts/:id/withdraw", h.Withdraw)
		api.POST("/transfers", h.Transfer)
		api.GET("/accounts/:id/transactions", h.ListTransactions)
	}

	// Start HTTP server.
	appLogger.Info(
		"wallet API started",
		zap.String("port", cfg.Port),
	)

	if err := router.Run(":" + cfg.Port); err != nil {
		appLogger.Fatal("server stopped", zap.Error(err))
	}
}
