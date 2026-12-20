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
	"github.com/thoufeee/common-system/nats"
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

	// PostgreSQL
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

	// NATS connection
	natsClient, err := nats.NewClient(
		nats.Config{
			URL:            cfg.NATSURL,
			ClientName:     cfg.NATSClientName,
			ConnectTimeout: cfg.NATSConnectTimeout,
			ReconnectWait:  cfg.NATSReconnectWait,
			MaxReconnects:  cfg.NATSMaxReconnects,
		},
		logger,
	)
	if err != nil {
		return fmt.Errorf("NATS connection failed: %w", err)
	}

	defer func() {
		if err := natsClient.Close(); err != nil {
			logger.Error("failed to close NATS connection", "error", err)
		}
	}()

	// Storage
	imageStorage := storage.NewLocalImageStorage(
		"./uploads",
		"http://localhost:8083/uploads",
	)

	// Repositories
	trainerServiceRepo := repository.NewTrainerServiceRepository(database)
	availabilityRepo := repository.NewAvailabilityRepository(database)
	bookingRepo := repository.NewBookingRepository(database)
	bookingTaskRepo := repository.NewBookingTaskRepository(database)
	bookingOutboxRepo := repository.NewBookingOutboxRepository(database)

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

	bookingTaskService := service.NewBookingTaskService(
		database,
		logger,
	)

	// Booking worker pool
	bookingWorkerPool := workers.NewBookingWorkerPool(
		5,
		50,
		bookingTaskRepo,
		bookingTaskService,
		logger,
	)

	// Booking scheduler
	bookingScheduler := workers.NewBookingScheduler(
		bookingTaskRepo,
		bookingWorkerPool,
		logger,
	)

	// Outbox publisher worker
	bookingOutboxWorker := workers.NewBookingOutboxWorker(
		bookingOutboxRepo,
		natsClient,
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
			"nats":    natsClient.Health(),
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

	// HTTP server//
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Application shutdown context
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	backgroundCtx, cancelBackground := context.WithCancel(ctx)
	defer cancelBackground()

	var backgroundWG sync.WaitGroup

	// Start booking workers
	backgroundWG.Add(1)
	go func() {
		defer backgroundWG.Done()
		bookingWorkerPool.Start(backgroundCtx)
	}()

	// Start booking scheduler
	backgroundWG.Add(1)
	go func() {
		defer backgroundWG.Done()
		bookingScheduler.Start(backgroundCtx)
	}()

	// Start outbox publisher
	backgroundWG.Add(1)
	go func() {
		defer backgroundWG.Done()
		bookingOutboxWorker.Start(backgroundCtx)
	}()

	logger.Info("booking background services started")

	// HTTP server errors
	serverErrors := make(chan error, 1)

	go func() {
		logger.Info("booking HTTP server started", "port", cfg.AppPort)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	var runErr error

	select {
	case <-ctx.Done():
		logger.Info("shutdown signal received")

	case err := <-serverErrors:
		runErr = fmt.Errorf("HTTP server failed: %w", err)
	}

	// Stop background workers and scheduler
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

	// Wait for background services
	backgroundWG.Wait()

	logger.Info("booking background services stopped")
	logger.Info("booking service stopped")

	return runErr
}
