package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for service session managemnt
type BookingSession struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	BookingID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_booking_session" json:"booking_id"`
	SessionSlotID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_booking_session" json:"session_slot_id"`

	Status string `gorm:"type:varchar(20);not null;default:SCHEDULED;index" json:"status"`

	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`

	AttendanceMarkedBy *uuid.UUID `gorm:"type:uuid" json:"attendance_marked_by,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
