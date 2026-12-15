package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for service availablity
type SessionSlot struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	TrainerID uuid.UUID `gorm:"type:uuid;not null;index" json:"trainer_id"`
	ServiceID uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`

	AvailabilityRuleID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_rule_session_date" json:"availability_rule_id"`

	SessionDate time.Time `gorm:"type:date;not null;uniqueIndex:idx_rule_session_date" json:"session_date"`

	StartAt time.Time `gorm:"type:timestamptz;not null;index" json:"start_at"`
	EndAt   time.Time `gorm:"type:timestamptz;not null" json:"end_at"`

	Capacity      int `gorm:"not null" json:"capacity"`
	ReservedCount int `gorm:"not null;default:0" json:"reserved_count"`

	Status string `gorm:"type:varchar(20);not null;default:AVAILABLE;index" json:"status"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
