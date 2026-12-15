package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for service session managemnt
type BookingSession struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BookingID uuid.UUID `gorm:"type:uuid;not null;index" json:"booking_id"`

	SessionSlotID uuid.UUID `gorm:"type:uuid;not null;index" json:"session_slot_id"`

	StartAt time.Time `gorm:"type:timestamptz;not null" json:"start_at"`
	EndAt   time.Time `gorm:"type:timestamptz;not null" json:"end_at"`

	Status string `gorm:"type:varchar(30);not null;default:RESERVED;index" json:"status"`

	CompletedAt *time.Time `json:"completed_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
