package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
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
	"github.com/thoufeee/booking-system/workers"
	"github.com/thoufeee/common-system/middleware"
)

func main() {
	if err := run(); err != nil {
		slog.Error("booking service stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Database
	database, err := db.ConnectPostgres(cfg, logger)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}

	defer func() {
		if err := db.ClosePostgres(database); err != nil {
			logger.Error("failed to close database", "error", err)
		}
	}()

	if err := db.RunMigrations(database, logger); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	// Storage
	imageStorage := storage.NewLocalImageStorage(
		"./uploads",
		"http://localhost:8083/uploads",
	)

	// Repositories
	trainerServiceRepo := repository.NewTrainerServiceRepository(database)
	availabilityRepo := repository.NewAvailabilityRepository(database)
	bookingRepo := repository.NewBookingRepository(database)

	// Background task repository
	bookingTaskRepo := repository.NewBookingTaskRepository(database)

	// Services
	trainerService := service.NewTrainerServiceService(
		trainerServiceRepo,
		imageStorage,
		logger,
	)

	availabilityService := service.NewAvailabilityService(
		availabilityRepo,
		logger,
	)

	bookingService := service.NewBookingService(
		bookingRepo,
		logger,
	)

	// Background task processor
	bookingTaskService := service.NewBookingTaskService(
		database,
		logger,
	)

	// Worker pool
	bookingWorkerPool := workers.NewBookingWorkerPool(
		5,  // Number of workers
		50, // Queue capacity
		bookingTaskRepo,
		bookingTaskService,
		logger,
	)

	// Cron scheduler
	bookingScheduler := workers.NewBookingScheduler(
		bookingTaskRepo,
		bookingWorkerPool,
		logger,
	)

	// Handlers
	trainerServiceHandler := handlers.NewTrainerServiceHandler(
		trainerService,
		logger,
	)

	availabilityHandler := handlers.NewAvailabilityHandler(
		availabilityService,
		logger,
	)

	bookingHandler := handlers.NewBookingHandler(
		bookingService,
		logger,
	)

	// Router
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "booking-service",
		})
	})

	api := router.Group("/api/v1")

	authMiddleware := middleware.Authentication(cfg.JWTSECRET)

	routes.RegisterTrainerServiceRoutes(
		api,
		trainerServiceHandler,
		authMiddleware,
	)

	routes.RegisterAvailabilityRoutes(
		api,
		availabilityHandler,
		authMiddleware,
	)

	routes.RegisterBookingRoutes(
		api,
		bookingHandler,
		authMiddleware,
	)

	router.Static("/uploads", "./uploads")

	// HTTP server
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Application context
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	backgroundCtx, cancelBackground := context.WithCancel(ctx)
	defer cancelBackground()

	// Start background services
	var backgroundWG sync.WaitGroup

	// Worker pool
	backgroundWG.Add(1)
	go func() {
		defer backgroundWG.Done()

		logger.Info("starting booking worker pool")
		bookingWorkerPool.Start(backgroundCtx)
	}()

	// Cron scheduler
	backgroundWG.Add(1)
	go func() {
		defer backgroundWG.Done()

		logger.Info("starting booking scheduler")
		bookingScheduler.Start(backgroundCtx)
	}()

	// HTTP server errors
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("booking HTTP server started",
			"port", cfg.AppPort,
		)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// Wait for shutdown signal or HTTP server error
	var runErr error

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")

	case err := <-serverErrors:
		runErr = fmt.Errorf("HTTP server failed: %w", err)
		logger.Error("HTTP server stopped unexpectedly", "error", err)
	}

	// Stop background services from claiming new work
	cancelBackground()

	// Graceful HTTP shutdown
	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP graceful shutdown failed", "error", err)

		if runErr == nil {
			runErr = fmt.Errorf("HTTP server shutdown failed: %w", err)
		}

		_ = server.Close()
	}

	cancelShutdown()

	// Wait for scheduler and worker pool to stop
	backgroundWG.Wait()

	logger.Info("booking background services stopped")

	logger.Info("booking service stopped")

	return runErr
}
