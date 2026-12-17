package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/thoufeee/booking-system/dto"
	"github.com/thoufeee/booking-system/repository"
	service "github.com/thoufeee/booking-system/services"
)

// booking handler model
type BookingHandler struct {
	Service *service.BookingService
	Logger  *slog.Logger
}

func NewBookingHandler(
	svc *service.BookingService,
	logger *slog.Logger,
) *BookingHandler {
	return &BookingHandler{
		Service: svc,
		Logger:  logger,
	}
}

// create ” ”
func (h *BookingHandler) CreateMonthlyBooking(c *gin.Context) {
	userID, err := getBookingUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var req dto.CreateMonthlyBookingRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	booking, err := h.Service.CreateMonthlyBooking(
		c.Request.Context(),
		userID,
		req,
	)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrServiceUnavailable):
			c.JSON(http.StatusNotFound, gin.H{"error": "service is unavailable"})

		case errors.Is(err, repository.ErrInvalidSlots):
			c.JSON(http.StatusBadRequest, gin.H{"error": "selected slots are invalid for this service or period"})

		case errors.Is(err, repository.ErrSlotUnavailable):
			c.JSON(http.StatusConflict, gin.H{"error": "one or more selected slots are no longer available"})

		case errors.Is(err, repository.ErrScheduleConflict):
			c.JSON(http.StatusConflict, gin.H{"error": "selected sessions conflict with another booking"})

		default:
			h.Logger.ErrorContext(c.Request.Context(),
				"create booking request failed",
				"user_id", userID,
				"error", err,
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create booking"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "monthly booking created; payment is pending",
		"data":    booking,
	})
}

// list ”  ”
func (h *BookingHandler) ListUserBookings(c *gin.Context) {
	userID, err := getBookingUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	bookings, err := h.Service.ListUserBookings(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": bookings,
	})
}

// list trainer ” ”
func (h *BookingHandler) ListTrainerBookings(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	bookings, err := h.Service.ListTrainerBookings(c.Request.Context(), trainerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch trainer bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": bookings,
	})
}

// get booking (user_id)
func getBookingUserID(c *gin.Context) (uuid.UUID, error) {
	value, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, errors.New("user ID missing from authentication context")
	}

	userIDString, ok := value.(string)
	if !ok {
		return uuid.Nil, errors.New("invalid user ID in authentication context")
	}

	userID, err := uuid.Parse(userIDString)
	if err != nil {
		return uuid.Nil, errors.New("invalid user ID")
	}

	role, exists := c.Get("user_role")
	if !exists || role != "user" {
		return uuid.Nil, errors.New("only users can create or view personal bookings")
	}

	return userID, nil
}
