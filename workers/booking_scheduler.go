package workers

import (
	"context"
	"log/slog"

	"github.com/robfig/cron/v3"
	"github.com/thoufeee/booking-system/repository"
)

// booking scheduler model
type BookingScheduler struct {
	TaskRepo *repository.BookingTaskRepository
	Pool     *BookingWorkerPool
	Logger   *slog.Logger
}

func NewBookingScheduler(
	taskRepo *repository.BookingTaskRepository,
	pool *BookingWorkerPool,
	logger *slog.Logger,
) *BookingScheduler {
	return &BookingScheduler{
		TaskRepo: taskRepo,
		Pool:     pool,
		Logger:   logger,
	}
}

// start
func (s *BookingScheduler) Start(ctx context.Context) {
	scheduler := cron.New()

	_, err := scheduler.AddFunc("@every 1m", func() {
		s.dispatch(ctx)
	})
	if err != nil {
		s.Logger.Error("failed to register booking cron job",
			"error", err,
		)
		return
	}

	// Process due tasks immediately on startup
	s.dispatch(ctx)

	scheduler.Start()

	s.Logger.Info("booking scheduler started",
		"interval", "1m",
	)

	<-ctx.Done()

	stopCtx := scheduler.Stop()
	<-stopCtx.Done()

	s.Logger.Info("booking scheduler stopped")
}

// dispatch
func (s *BookingScheduler) dispatch(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}

	tasks, err := s.TaskRepo.ClaimDueTasks(ctx, 50)
	if err != nil {
		s.Logger.Error("failed to claim due booking tasks",
			"error", err,
		)
		return
	}

	if len(tasks) == 0 {
		return
	}

	s.Logger.Info("claimed booking tasks",
		"count", len(tasks),
	)

	for _, task := range tasks {
		if err := s.Pool.Enqueue(ctx, task); err != nil {
			s.Logger.Error("failed to enqueue booking task",
				"task_id", task.ID,
				"error", err,
			)
			// The task remains PROCESSING and will be reclaimed
			// after its stale lock timeout
			return
		}
	}
}
