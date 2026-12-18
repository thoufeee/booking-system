package workers

import (
	"context"
	"log/slog"
	"sync"

	"github.com/thoufeee/booking-system/models"
	"github.com/thoufeee/booking-system/repository"
)

type TaskProcessor interface {
	ProcessTask(ctx context.Context, task models.BookingTask) error
}

// booking worker model
type BookingWorkerPool struct {
	WorkerCount int

	queue     chan models.BookingTask
	processor TaskProcessor
	tasks     *repository.BookingTaskRepository
	logger    *slog.Logger

	wg sync.WaitGroup
}

// new worker pool
func NewBookingWorkerPool(
	workerCount int,
	queueSize int,
	tasks *repository.BookingTaskRepository,
	processor TaskProcessor,
	logger *slog.Logger,
) *BookingWorkerPool {

	if workerCount <= 0 {
		workerCount = 5
	}
	if queueSize <= 0 {
		queueSize = 50
	}

	return &BookingWorkerPool{
		WorkerCount: workerCount,
		queue:       make(chan models.BookingTask, queueSize),
		tasks:       tasks,
		processor:   processor,
		logger:      logger,
	}
}

// to start
func (p *BookingWorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.WorkerCount; i++ {
		workerID := i + 1

		p.wg.Add(1)

		go func() {
			defer p.wg.Done()

			p.logger.Info("booking worker started",
				"worker_id", workerID,
			)

			for {
				select {
				case <-ctx.Done():
					return

				case task := <-p.queue:
					if ctx.Err() != nil {
						return
					}
					p.process(ctx, workerID, task)
				}
			}
		}()
	}

	<-ctx.Done()
	p.wg.Wait()

	p.logger.Info("booking worker pool stopped")
}

// enqueue
func (p *BookingWorkerPool) Enqueue(
	ctx context.Context,
	task models.BookingTask,
) error {
	select {
	case p.queue <- task:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// process
func (p *BookingWorkerPool) process(
	ctx context.Context,
	workerID int,
	task models.BookingTask,
) {
	p.logger.Info("processing booking task",
		"worker_id", workerID,
		"task_id", task.ID,
		"booking_id", task.BookingID,
		"task_type", task.TaskType,
	)

	if err := p.processor.ProcessTask(ctx, task); err != nil {
		p.logger.Error("booking task failed",
			"worker_id", workerID,
			"task_id", task.ID,
			"error", err,
		)

		if failErr := p.tasks.FailTask(ctx, task, err); failErr != nil {
			p.logger.Error("failed to update booking task",
				"task_id", task.ID,
				"error", failErr,
			)
		}
		return
	}

	if err := p.tasks.CompleteTask(ctx, task); err != nil {
		p.logger.Error("failed to complete booking task",
			"task_id", task.ID,
			"error", err,
		)
		return
	}

	p.logger.Info("booking task completed",
		"worker_id", workerID,
		"task_id", task.ID,
	)
}

func (p *BookingWorkerPool) Wait() {
	p.wg.Wait()
}
