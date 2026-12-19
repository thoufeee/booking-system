package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// booking task service model
type BookingTaskService struct {
	DB     *gorm.DB
	Logger *slog.Logger
}

func NewBookingTaskService(
	db *gorm.DB,
	logger *slog.Logger,
) *BookingTaskService {
	return &BookingTaskService{
		DB:     db,
		Logger: logger,
	}
}

// process task
func (s *BookingTaskService) ProcessTask(
	ctx context.Context,
	task models.BookingTask,
) error {

	switch task.TaskType {
	case models.TaskPaymentExpiry:
		return s.expirePendingPayment(ctx, task.BookingID)

	case models.TaskSubscriptionExpiry:
		return s.expireSubscription(ctx, task.BookingID)

	case models.TaskSubscriptionReminder:
		return s.createReminderEvent(ctx, task)

	default:
		return fmt.Errorf("unknown booking task type: %s", task.TaskType)
	}
}

// expired payment
func (s *BookingTaskService) expirePendingPayment(
	ctx context.Context,
	bookingID uuid.UUID,
) error {

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var booking models.Booking

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&booking, "id = ?", bookingID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		// Payment already succeeded or booking was otherwise changed
		if booking.Status != models.BookingPendingPayment {
			return nil
		}

		if booking.PaymentStatus != "PENDING" {
			return nil
		}

		if err := releaseFutureSessions(tx, booking.ID); err != nil {
			return err
		}

		if err := tx.Model(&booking).Updates(map[string]interface{}{
			"status":         models.BookingExpired,
			"payment_status": "EXPIRED",
			"updated_at":     time.Now().UTC(),
		}).Error; err != nil {
			return err
		}

		s.Logger.InfoContext(ctx, "pending booking expired",
			"booking_id", booking.ID,
			"user_id", booking.UserID,
		)

		return insertBookingOutboxEvent(
			tx,
			booking,
			"booking.payment.expired",
			"payment_expired",
		)
	})
}

// expired subscription
func (s *BookingTaskService) expireSubscription(
	ctx context.Context,
	bookingID uuid.UUID,
) error {

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var booking models.Booking

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&booking, "id = ?", bookingID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		if booking.Status != models.BookingConfirmed {
			return nil
		}

		if time.Now().UTC().Before(booking.PeriodEnd) {
			return errors.New("subscription expiry task ran before period end")
		}

		if err := releaseFutureSessions(tx, booking.ID); err != nil {
			return err
		}

		if err := tx.Model(&booking).Updates(map[string]interface{}{
			"status":     models.BookingExpired,
			"updated_at": time.Now().UTC(),
		}).Error; err != nil {
			return err
		}

		s.Logger.InfoContext(ctx, "monthly subscription expired",
			"booking_id", booking.ID,
			"user_id", booking.UserID,
			"trainer_id", booking.TrainerID,
		)

		return insertBookingOutboxEvent(
			tx,
			booking,
			"booking.expired",
			"subscription_expired",
		)
	})
}

// reminder
func (s *BookingTaskService) createReminderEvent(
	ctx context.Context,
	task models.BookingTask,
) error {

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var booking models.Booking

		if err := tx.First(&booking, "id = ?", task.BookingID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		// Do not send reminders for unpaid or cancelled bookings
		if booking.Status != models.BookingConfirmed {
			return nil
		}

		daysRemaining := int(time.Until(booking.PeriodEnd).Hours() / 24)
		if daysRemaining < 0 {
			daysRemaining = 0
		}

		return insertBookingOutboxEvent(
			tx,
			booking,
			"booking.reminder",
			task.ID.String(),
			map[string]interface{}{
				"reminder_type":  "subscription_expiring",
				"days_remaining": daysRemaining,
			},
		)
	})
}

// Release only future reserved sessions
// Historical completed sessions remain unchanged
func releaseFutureSessions(
	tx *gorm.DB,
	bookingID uuid.UUID,
) error {

	var sessions []models.BookingSession

	if err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(
			"booking_id = ? AND status = ? AND start_at > ?",
			bookingID,
			models.BookingSessionReserved,
			time.Now().UTC(),
		).
		Find(&sessions).Error; err != nil {
		return err
	}

	for _, session := range sessions {
		var slot models.SessionSlot

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&slot, "id = ?", session.SessionSlotID).Error; err != nil {
			return err
		}

		if slot.ReservedCount > 0 {
			slot.ReservedCount--
		}

		if slot.Status == "FULL" && slot.ReservedCount < slot.Capacity {
			slot.Status = "AVAILABLE"
		}

		if err := tx.Model(&slot).Updates(map[string]interface{}{
			"reserved_count": slot.ReservedCount,
			"status":         slot.Status,
			"updated_at":     time.Now().UTC(),
		}).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.BookingSession{}).
			Where("id = ?", session.ID).
			Update("status", models.BookingSessionCancelled).Error; err != nil {
			return err
		}
	}

	return nil
}

func insertBookingOutboxEvent(
	tx *gorm.DB,
	booking models.Booking,
	eventType string,
	idempotencyKey string,
	extra ...map[string]interface{},
) error {
	payload := map[string]interface{}{
		"booking_id":   booking.ID,
		"user_id":      booking.UserID,
		"trainer_id":   booking.TrainerID,
		"service_name": booking.ServiceNameSnapshot,
		"period_end":   booking.PeriodEnd.Format("2006-01-02"),
	}

	for _, fields := range extra {
		for key, value := range fields {
			payload[key] = value
		}
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	event := models.BookingOutboxEvent{
		EventID:        uuid.NewString(),
		Subject:        eventType,
		EventType:      eventType,
		IdempotencyKey: idempotencyKey,
		Payload:        raw,
		Status:         models.OutboxPending,
		NextAttemptAt:  time.Now().UTC(),
	}

	return tx.Create(&event).Error
}
