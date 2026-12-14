package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for schedule booking
type BookingSchedule struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	BookingID          uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_booking_schedule" json:"booking_id"`
	AvailabilityRuleID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_booking_schedule" json:"availability_rule_id"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
