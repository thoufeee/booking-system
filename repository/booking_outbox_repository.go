package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/thoufeee/booking-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// outbox booking_model
type BookingOutboxRepository struct {
	DB *gorm.DB
}

func NewBookingOutboxRepository(db *gorm.DB) *BookingOutboxRepository {
	return &BookingOutboxRepository{DB: db}
}

// const variables
const (
	outboxMaxAttempts = 10
	outboxLockTimeout = 5 * time.Minute
)

// pending events
func (r *BookingOutboxRepository) ClaimPendingEvents(
	ctx context.Context,
	limit int,
) ([]models.BookingOutboxEvent, error) {

	if limit <= 0 {
		return nil, errors.New("claim limit must be greater than zero")
	}
	if limit > 100 {
		limit = 100
	}

	var events []models.BookingOutboxEvent

	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		staleBefore := now.Add(-outboxLockTimeout)

		// Permanently fail events that exhausted retries while locked
		if err := tx.Model(&models.BookingOutboxEvent{}).
			Where(
				"status = ? AND locked_at < ? AND attempts >= ?",
				models.OutboxProcessing,
				staleBefore,
				outboxMaxAttempts,
			).
			Updates(map[string]interface{}{
				"status":     models.OutboxFailed,
				"locked_at":  nil,
				"last_error": "worker lock expired after maximum attempts",
			}).Error; err != nil {
			return err
		}

		// Claim due events and recover stale processing events
		if err := tx.
			Clauses(clause.Locking{
				Strength: "UPDATE",
				Options:  "SKIP LOCKED",
			}).
			Where(
				"(status = ? AND next_attempt_at <= ?) OR "+
					"(status = ? AND locked_at < ? AND attempts < ?)",
				models.OutboxPending,
				now,
				models.OutboxProcessing,
				staleBefore,
				outboxMaxAttempts,
			).
			Order("created_at ASC").
			Limit(limit).
			Find(&events).Error; err != nil {
			return err
		}

		for i := range events {
			lockedAt := now.Truncate(time.Microsecond)

			if err := tx.Model(&models.BookingOutboxEvent{}).
				Where("id = ?", events[i].ID).
				Updates(map[string]interface{}{
					"status":    models.OutboxProcessing,
					"locked_at": lockedAt,
					"attempts":  gorm.Expr("attempts + 1"),
				}).Error; err != nil {
				return err
			}

			events[i].Status = models.OutboxProcessing
			events[i].LockedAt = &lockedAt
			events[i].Attempts++
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("claim outbox events: %w", err)
	}

	return events, nil
}

// to mark publish events
func (r *BookingOutboxRepository) MarkPublished(
	ctx context.Context,
	event models.BookingOutboxEvent,
) error {

	if event.LockedAt == nil {
		return errors.New("outbox event has no lock timestamp")
	}

	now := time.Now().UTC()

	result := r.DB.WithContext(ctx).
		Model(&models.BookingOutboxEvent{}).
		Where(
			"id = ? AND status = ? AND locked_at = ?",
			event.ID,
			models.OutboxProcessing,
			*event.LockedAt,
		).
		Updates(map[string]interface{}{
			"status":       models.OutboxPublished,
			"published_at": now,
			"locked_at":    nil,
			"last_error":   "",
		})

	if result.Error != nil {
		return fmt.Errorf("mark outbox event published: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("outbox event claim was lost before completion")
	}

	return nil
}

// to mark event failed
func (r *BookingOutboxRepository) MarkFailed(
	ctx context.Context,
	event models.BookingOutboxEvent,
	eventErr error,
) error {

	if event.LockedAt == nil {
		return errors.New("outbox event has no lock timestamp")
	}
	if eventErr == nil {
		return errors.New("event error is required")
	}

	status := models.OutboxPending
	nextAttempt := time.Now().UTC().Add(
		time.Duration(1<<min(event.Attempts, 6)) * 5 * time.Second,
	)

	if event.Attempts >= outboxMaxAttempts {
		status = models.OutboxFailed
	}

	result := r.DB.WithContext(ctx).
		Model(&models.BookingOutboxEvent{}).
		Where(
			"id = ? AND status = ? AND locked_at = ?",
			event.ID,
			models.OutboxProcessing,
			*event.LockedAt,
		).
		Updates(map[string]interface{}{
			"status":          status,
			"last_error":      eventErr.Error(),
			"next_attempt_at": nextAttempt,
			"locked_at":       nil,
		})

	if result.Error != nil {
		return fmt.Errorf("update failed outbox event: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("outbox event claim was lost before failure update")
	}

	return nil
}
