package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for manage the service by trainer
type AvailabilityException struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	TrainerID uuid.UUID `gorm:"type:uuid;not null;index" json:"trainer_id"`
	RuleID    uuid.UUID `gorm:"type:uuid;not null;index" json:"rule_id"`

	Date time.Time `gorm:"type:date;not null;uniqueIndex:idx_rule_exception_date" json:"date"`

	// True means the entire recurring availability is blocked
	IsBlocked bool `gorm:"not null;default:true" json:"is_blocked"`

	// Optional modified hours when the date is not fully blocked
	StartTime *time.Time `gorm:"type:time" json:"start_time,omitempty"`
	EndTime   *time.Time `gorm:"type:time" json:"end_time,omitempty"`

	Reason string `gorm:"type:text" json:"reason"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
