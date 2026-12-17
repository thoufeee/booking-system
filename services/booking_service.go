package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/dto"
	"github.com/thoufeee/booking-system/models"
	"github.com/thoufeee/booking-system/repository"
)

// model for booking service
type BookingService struct {
	Repo   *repository.BookingRepository
	Logger *slog.Logger
}

func NewBookingService(
	repo *repository.BookingRepository,
	logger *slog.Logger,
) *BookingService {
	return &BookingService{
		Repo:   repo,
		Logger: logger,
	}
}

// create ” ”
func (s *BookingService) CreateMonthlyBooking(
	ctx context.Context,
	userID uuid.UUID,
	req dto.CreateMonthlyBookingRequest,
) (*models.Booking, error) {

	serviceID, err := uuid.Parse(req.ServiceID)
	if err != nil {
		return nil, errors.New("invalid service ID")
	}

	if len(req.SessionSlotIDs) == 0 || len(req.SessionSlotIDs) > 100 {
		return nil, errors.New("select between 1 and 100 session slots")
	}

	slotIDs := make([]uuid.UUID, 0, len(req.SessionSlotIDs))
	seen := make(map[uuid.UUID]struct{}, len(req.SessionSlotIDs))

	for _, rawID := range req.SessionSlotIDs {
		id, err := uuid.Parse(rawID)
		if err != nil {
			return nil, errors.New("invalid session slot ID")
		}

		if _, exists := seen[id]; exists {
			return nil, errors.New("duplicate session slot IDs are not allowed")
		}

		seen[id] = struct{}{}
		slotIDs = append(slotIDs, id)
	}

	periodStart, err := time.Parse("2006-01-02", req.PeriodStart)
	if err != nil {
		return nil, errors.New("period_start must use YYYY-MM-DD format")
	}

	// A subscription period is one calendar month
	periodEnd := periodStart.AddDate(0, 1, 0)

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if periodStart.Before(today) {
		return nil, errors.New("subscription start date cannot be in the past")
	}

	booking, err := s.Repo.CreateMonthlyBooking(
		ctx,
		userID,
		serviceID,
		slotIDs,
		periodStart,
		periodEnd,
	)
	if err != nil {
		s.Logger.ErrorContext(
			ctx,
			"monthly booking creation failed",
			"user_id", userID,
			"service_id", serviceID,
			"error", err,
		)
		return nil, err
	}

	s.Logger.InfoContext(
		ctx,
		"monthly booking created",
		"booking_id", booking.ID,
		"user_id", userID,
		"trainer_id", booking.TrainerID,
		"service_id", booking.ServiceID,
		"monthly_price_paise", booking.MonthlyPricePaise,
		"reserved_sessions", len(slotIDs),
		"status", booking.Status,
	)

	return booking, nil
}

// list ” ”
func (s *BookingService) ListUserBookings(
	ctx context.Context,
	userID uuid.UUID,
) ([]models.Booking, error) {

	bookings, err := s.Repo.ListByUser(ctx, userID)
	if err != nil {
		s.Logger.ErrorContext(ctx, "failed to list user bookings",
			"user_id", userID,
			"error", err,
		)
		return nil, fmt.Errorf("list user bookings: %w", err)
	}

	return bookings, nil
}

// list trainer  bookings ” ”
func (s *BookingService) ListTrainerBookings(
	ctx context.Context,
	trainerID uuid.UUID,
) ([]models.Booking, error) {

	bookings, err := s.Repo.ListByTrainer(ctx, trainerID)
	if err != nil {
		s.Logger.ErrorContext(ctx, "failed to list trainer bookings",
			"trainer_id", trainerID,
			"error", err,
		)
		return nil, fmt.Errorf("list trainer bookings: %w", err)
	}

	return bookings, nil
}
