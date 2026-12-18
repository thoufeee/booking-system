package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// errors
var (
	ErrServiceUnavailable = errors.New("service is unavailable")
	ErrInvalidSlots       = errors.New("invalid session slots")
	ErrSlotUnavailable    = errors.New("one or more session slots are unavailable")
	ErrScheduleConflict   = errors.New("session schedule conflicts with another booking")
)

// booking repo model
type BookingRepository struct {
	DB *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{DB: db}
}

// create ” ”
func (r *BookingRepository) CreateMonthlyBooking(
	ctx context.Context,
	userID uuid.UUID,
	serviceID uuid.UUID,
	slotIDs []uuid.UUID,
	periodStart time.Time,
	periodEnd time.Time,
) (*models.Booking, error) {

	var booking models.Booking

	// Lock slots in a consistent order to reduce deadlock risk
	sortedIDs := append([]uuid.UUID(nil), slotIDs...)
	sort.Slice(sortedIDs, func(i, j int) bool {
		return sortedIDs[i].String() < sortedIDs[j].String()
	})

	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// Fetch the active service
		var trainerService models.TrainerService

		if err := tx.
			Where("id = ? AND is_active = ?", serviceID, true).
			First(&trainerService).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrServiceUnavailable
			}
			return err
		}

		// Lock all selected slots
		var slots []models.SessionSlot

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id IN ?", sortedIDs).
			Order("id ASC").
			Find(&slots).Error; err != nil {
			return err
		}

		if len(slots) != len(sortedIDs) {
			return ErrInvalidSlots
		}

		// Validate every slot belongs to the selected service
		// and the service's trainer
		for _, slot := range slots {
			if slot.ServiceID != trainerService.ID ||
				slot.TrainerID != trainerService.TrainerID {
				return ErrInvalidSlots
			}

			slotDate := slot.SessionDate.Format("2006-01-02")
			startDate := periodStart.Format("2006-01-02")
			endDate := periodEnd.Format("2006-01-02")

			if slotDate < startDate || slotDate >= endDate {
				return ErrInvalidSlots
			}

			if slot.Status != "AVAILABLE" || slot.ReservedCount >= slot.Capacity {
				return ErrSlotUnavailable
			}
		}

		// Check that the selected sessions do not overlap each other
		sort.Slice(slots, func(i, j int) bool {
			return slots[i].StartAt.Before(slots[j].StartAt)
		})

		for i := 1; i < len(slots); i++ {
			if slots[i].StartAt.Before(slots[i-1].EndAt) {
				return ErrScheduleConflict
			}
		}

		// Prevent the same user from booking overlapping sessions
		// with another active or pending booking
		for _, slot := range slots {
			var conflicts int64

			err := tx.Model(&models.BookingSession{}).
				Joins("JOIN bookings ON bookings.id = booking_sessions.booking_id").
				Where("bookings.user_id = ?", userID).
				Where("bookings.status IN ?", []string{
					models.BookingPendingPayment,
					models.BookingConfirmed,
				}).
				Where("booking_sessions.status = ?", models.BookingSessionReserved).
				Where("booking_sessions.start_at < ?", slot.EndAt).
				Where("booking_sessions.end_at > ?", slot.StartAt).
				Count(&conflicts).Error

			if err != nil {
				return err
			}

			if conflicts > 0 {
				return ErrScheduleConflict
			}
		}

		// Create the monthly subscription
		booking = models.Booking{
			UserID:                 userID,
			TrainerID:              trainerService.TrainerID,
			ServiceID:              trainerService.ID,
			ServiceNameSnapshot:    trainerService.Name,
			SpecializationSnapshot: trainerService.Specialization,
			ServiceImageSnapshot:   trainerService.ImageURL,
			MonthlyPricePaise:      trainerService.MonthlyPricePaise,
			Currency:               trainerService.Currency,
			PeriodStart:            periodStart,
			PeriodEnd:              periodEnd,
			Status:                 models.BookingPendingPayment,
			PaymentStatus:          "PENDING",
		}

		if err := tx.Create(&booking).Error; err != nil {
			return err
		}

		// Reserve each individual occurrence
		sessions := make([]models.BookingSession, 0, len(slots))

		for i := range slots {
			slot := &slots[i]

			slot.ReservedCount++

			if slot.ReservedCount >= slot.Capacity {
				slot.Status = "FULL"
			}

			if err := tx.Model(&models.SessionSlot{}).
				Where("id = ?", slot.ID).
				Updates(map[string]interface{}{
					"reserved_count": slot.ReservedCount,
					"status":         slot.Status,
					"updated_at":     time.Now(),
				}).Error; err != nil {
				return err
			}

			sessions = append(sessions, models.BookingSession{
				BookingID:     booking.ID,
				SessionSlotID: slot.ID,
				StartAt:       slot.StartAt,
				EndAt:         slot.EndAt,
				Status:        models.BookingSessionReserved,
			})
		}

		if len(sessions) > 0 {
			if err := tx.Create(&sessions).Error; err != nil {
				return err
			}
		}

		// Schedule payment expiry and subscription reminders
		paymentExpiry := time.Now().UTC().Add(15 * time.Minute)

		if err := ScheduleBookingTasks(
			tx,
			booking,
			paymentExpiry,
		); err != nil {
			return fmt.Errorf("schedule booking tasks: %w", err)
		}

		return nil
	})

	// Check transaction error
	if err != nil {
		return nil, fmt.Errorf("create monthly booking transaction: %w", err)
	}

	return &booking, nil

}

// list ” ”
func (r *BookingRepository) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
) ([]models.Booking, error) {

	var bookings []models.Booking

	err := r.DB.WithContext(ctx).
		Preload("Sessions").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(50).
		Find(&bookings).Error

	return bookings, err
}

// list ” ” (trainer)
func (r *BookingRepository) ListByTrainer(
	ctx context.Context,
	trainerID uuid.UUID,
) ([]models.Booking, error) {

	var bookings []models.Booking

	err := r.DB.WithContext(ctx).
		Preload("Sessions").
		Where("trainer_id = ?", trainerID).
		Order("created_at DESC").
		Limit(50).
		Find(&bookings).Error

	return bookings, err
}
