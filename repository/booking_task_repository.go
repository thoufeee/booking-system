package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// booking task repo model
type BookingTaskRepository struct {
	DB     *gorm.DB
	Logger *slog.Logger
}

func NewBookingTaskRepository(db *gorm.DB) *BookingTaskRepository {
	return &BookingTaskRepository{
		DB:     db,
		Logger: slog.Default(),
	}
}

// ScheduleBookingTasks inserts all scheduled tasks inside
// the same transaction as the booking creation
func ScheduleBookingTasks(
	tx *gorm.DB,
	booking models.Booking,
	paymentExpiry time.Time,
) error {

	now := time.Now().UTC()

	tasks := []models.BookingTask{
		{
			BookingID:      booking.ID,
			TaskType:       models.TaskPaymentExpiry,
			IdempotencyKey: booking.ID.String() + ":payment-expiry",
			RunAt:          paymentExpiry,
			Status:         models.TaskPending,
			MaxAttempts:    5,
		},
		{
			BookingID:      booking.ID,
			TaskType:       models.TaskSubscriptionExpiry,
			IdempotencyKey: booking.ID.String() + ":subscription-expiry",
			RunAt:          booking.PeriodEnd,
			Status:         models.TaskPending,
			MaxAttempts:    5,
		},
	}

	// Schedule reminders 7, 3 and 1 day before subscription expiry
	for _, days := range []int{7, 3, 1} {
		reminderTime := booking.PeriodEnd.AddDate(0, 0, -days)

		if !reminderTime.After(now) {
			continue
		}

		tasks = append(tasks, models.BookingTask{
			BookingID: booking.ID,
			TaskType:  models.TaskSubscriptionReminder,
			IdempotencyKey: fmt.Sprintf("%s:reminder:%d",
				booking.ID.String(), days),
			RunAt:       reminderTime,
			Status:      models.TaskPending,
			MaxAttempts: 5,
		})
	}

	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "idempotency_key"},
		},
		DoNothing: true,
	}).Create(&tasks).Error

	if err != nil {
		return fmt.Errorf("schedule booking tasks: %w", err)
	}

	return nil
}

// ClaimDueTasks atomically claims due tasks
// SKIP LOCKED allows multiple scheduler instances to work
// without claiming the same task simultaneously
func (r *BookingTaskRepository) ClaimDueTasks(
	ctx context.Context,
	limit int,
) ([]models.BookingTask, error) {

	if limit <= 0 {
		return nil, errors.New("task limit must be greater than zero")
	}

	if limit > 100 {
		limit = 100
	}

	var tasks []models.BookingTask

	now := time.Now().UTC()
	staleBefore := now.Add(-5 * time.Minute)

	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// Tasks that exhausted their attempts while processing
		// are moved to FAILED after their lock becomes stale
		if err := tx.Model(&models.BookingTask{}).
			Where(
				"status = ? AND locked_at < ? AND attempts >= max_attempts",
				models.TaskProcessing,
				staleBefore,
			).
			Updates(map[string]interface{}{
				"status":     models.TaskFailed,
				"locked_at":  nil,
				"last_error": "maximum attempts exceeded after worker interruption",
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

		// Claim pending due tasks and stale processing tasks
		if err := tx.
			Clauses(clause.Locking{
				Strength: "UPDATE",
				Options:  "SKIP LOCKED",
			}).
			Where(
				"(status = ? AND run_at <= ?) OR "+
					"(status = ? AND locked_at < ? AND attempts < max_attempts)",
				models.TaskPending,
				now,
				models.TaskProcessing,
				staleBefore,
			).
			Order("run_at ASC").
			Limit(limit).
			Find(&tasks).Error; err != nil {
			return err
		}

		// Mark claimed tasks as PROCESSING
		for i := range tasks {
			task := &tasks[i]

			// A unique lock timestamp acts as a simple claim token
			lockedAt := time.Now().UTC()

			result := tx.Model(&models.BookingTask{}).
				Where("id = ?", task.ID).
				Updates(map[string]interface{}{
					"status":     models.TaskProcessing,
					"locked_at":  lockedAt,
					"attempts":   gorm.Expr("attempts + 1"),
					"updated_at": lockedAt,
				})

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected != 1 {
				return errors.New("failed to claim booking task")
			}

			task.Status = models.TaskProcessing
			task.LockedAt = &lockedAt
			task.Attempts++
		}

		return nil
	})

	if err != nil {
		r.Logger.ErrorContext(ctx,
			"failed to claim booking tasks",
			"error", err,
		)
		return nil, err
	}

	if len(tasks) > 0 {
		r.Logger.InfoContext(ctx,
			"booking tasks claimed",
			"count", len(tasks),
		)
	}

	return tasks, nil
}

// CompleteTask marks a task completed
//
// The lock timestamp prevents an older worker from completing
// a task that has already been reclaimed by another worker
func (r *BookingTaskRepository) CompleteTask(
	ctx context.Context,
	task models.BookingTask,
) error {

	if task.LockedAt == nil {
		return errors.New("task lock timestamp is missing")
	}

	now := time.Now().UTC()

	result := r.DB.WithContext(ctx).
		Model(&models.BookingTask{}).
		Where(
			"id = ? AND status = ? AND locked_at = ?",
			task.ID,
			models.TaskProcessing,
			*task.LockedAt,
		).
		Updates(map[string]interface{}{
			"status":       models.TaskCompleted,
			"completed_at": now,
			"locked_at":    nil,
			"last_error":   "",
			"updated_at":   now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("task claim was lost before completion")
	}

	r.Logger.InfoContext(ctx,
		"booking task marked completed",
		"task_id", task.ID,
		"booking_id", task.BookingID,
	)

	return nil
}

// FailTask retries a failed task using exponential backoff
func (r *BookingTaskRepository) FailTask(
	ctx context.Context,
	task models.BookingTask,
	taskErr error,
) error {

	if taskErr == nil {
		return errors.New("task error cannot be nil")
	}

	if task.LockedAt == nil {
		return errors.New("task lock timestamp is missing")
	}

	now := time.Now().UTC()

	status := models.TaskPending

	if task.Attempts >= task.MaxAttempts {
		status = models.TaskFailed
	}

	// Retry delay:
	// attempt 1 = 10 seconds
	// attempt 2 = 20 seconds
	// attempt 3 = 40 seconds
	// attempt 4 = 80 seconds
	// attempt 5 = FAILED
	delay := time.Duration(1<<min(task.Attempts, 6)) *
		5 * time.Second

	result := r.DB.WithContext(ctx).
		Model(&models.BookingTask{}).
		Where(
			"id = ? AND status = ? AND locked_at = ?",
			task.ID,
			models.TaskProcessing,
			*task.LockedAt,
		).
		Updates(map[string]interface{}{
			"status":     status,
			"run_at":     now.Add(delay),
			"locked_at":  nil,
			"last_error": taskErr.Error(),
			"updated_at": now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("task claim was lost before failure update")
	}

	r.Logger.ErrorContext(ctx,
		"booking task processing failed",
		"task_id", task.ID,
		"booking_id", task.BookingID,
		"attempts", task.Attempts,
		"status", status,
		"error", taskErr,
	)

	return nil
}

// CancelPendingTasks cancels scheduled tasks for a booking
// Use this when a booking is paid, cancelled or otherwise changed
func (r *BookingTaskRepository) CancelPendingTasks(
	tx *gorm.DB,
	bookingID uuid.UUID,
	taskType string,
) error {

	return tx.Model(&models.BookingTask{}).
		Where(
			"booking_id = ? AND task_type = ? AND status = ?",
			bookingID,
			taskType,
			models.TaskPending,
		).
		Updates(map[string]interface{}{
			"status":     models.TaskCompleted,
			"updated_at": time.Now().UTC(),
		}).Error
}
