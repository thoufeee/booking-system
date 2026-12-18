package db

import (
	"fmt"
	"log/slog"

	"github.com/thoufeee/booking-system/models"
	"gorm.io/gorm"
)

// for migration
func RunMigrations(database *gorm.DB, logger *slog.Logger) error {
	err := database.AutoMigrate(
		&models.TrainerService{},
		&models.AvailabilityRule{},
		&models.AvailabilityException{},
		&models.Booking{},
		&models.BookingSchedule{},
		&models.SessionSlot{},
		&models.BookingSession{},
		&models.Payment{},
		&models.BookingTask{},
		&models.BookingOutboxEvent{},
	)

	if err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	logger.Info("database migrations completed successfully")

	return nil
}
