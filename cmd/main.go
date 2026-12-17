package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/thoufeee/booking-system/config"
	"github.com/thoufeee/booking-system/db"
	"github.com/thoufeee/booking-system/handlers"
	"github.com/thoufeee/booking-system/repository"
	"github.com/thoufeee/booking-system/routes"
	service "github.com/thoufeee/booking-system/services"
	"github.com/thoufeee/booking-system/storage"
	"github.com/thoufeee/common-system/middleware"
)

// entry point
func main() {
	if err := run(); err != nil {
		slog.Error("booking service stopped with error", "error", err)
		os.Exit(1)
	}
}

// to load app
func run() error {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	//  Set Gin mode
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Connect PostgreSQL
	database, err := db.ConnectPostgres(cfg, logger)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	// Close database connection on shutdown
	defer func() {
		if err := db.ClosePostgres(database); err != nil {
			logger.Error("failed to close database", "error", err)
		}
	}()

	//Run database migrations
	if err := db.RunMigrations(database, logger); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	// Image storage
	imageStorage := storage.NewLocalImageStorage(
		"./uploads",
		"http://localhost:8083/uploads",
	)

	// Repositories >>

	// trainer
	trainerServiceRepo := repository.NewTrainerServiceRepository(database)

	// availability
	availabilityRepo := repository.NewAvailabilityRepository(database)

	// booking
	bookingRepo := repository.NewBookingRepository(database)

	// services >>>

	// trainer
	trainerService := service.NewTrainerServiceService(
		trainerServiceRepo,
		imageStorage,
		logger,
	)

	// availability
	availabilityService := service.NewAvailabilityService(
		availabilityRepo,
		logger,
	)

	// booking
	bookingService := service.NewBookingService(
		bookingRepo,
		logger,
	)

	// Handlers

	// trainer
	trainerServiceHandler := handlers.NewTrainerServiceHandler(
		trainerService,
		logger,
	)

	// availability
	availabilityHandler := handlers.NewAvailabilityHandler(
		availabilityService,
		logger,
	)

	// booking
	bookingHandler := handlers.NewBookingHandler(
		bookingService,
		logger,
	)

	// Initialize Gin router
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "booking-service",
		})
	})

	// Routes >>
	api := router.Group("/api/v1")

	// trainer
	routes.RegisterTrainerServiceRoutes(
		api,
		trainerServiceHandler,
		middleware.Authentication(cfg.JWTSECRET),
	)

	// availability
	routes.RegisterAvailabilityRoutes(
		api,
		availabilityHandler,
		middleware.Authentication(cfg.JWTSECRET),
	)

	// booking
	routes.RegisterBookingRoutes(
		api,
		bookingHandler,
		middleware.Authentication(cfg.JWTSECRET),
	)

	// Serve uploaded images
	router.Static("/uploads", "./uploads")

	//  Initialize HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Listen for OS shutdown signals
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	// Start HTTP server
	go func() {
		logger.Info("booking service started", "port", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	//  Wait for shutdown signal or server error
	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")

	case err := <-serverErrors:
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	// Graceful HTTP shutdown
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("HTTP server shutdown failed: %w", err)
	}

	logger.Info("booking service stopped gracefully")

	return nil
}
