package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for service availablity
type AvailabilityRule struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TrainerID uuid.UUID `gorm:"type:uuid;not null;index" json:"trainer_id"`
	ServiceID uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`

	// Sunday = 0, Monday = 1 ... Saturday = 6.
	DayOfWeek int `gorm:"not null;index" json:"day_of_week"`

	StartTime time.Time `gorm:"type:time;not null" json:"start_time"`
	EndTime   time.Time `gorm:"type:time;not null" json:"end_time"`

	Timezone string `gorm:"type:varchar(100);not null" json:"timezone"`

	Capacity int `gorm:"not null;default:1" json:"capacity"`

	EffectiveFrom  time.Time  `gorm:"type:date;not null" json:"effective_from"`
	EffectiveUntil *time.Time `gorm:"type:date" json:"effective_until"`

	IsActive bool `gorm:"not null;default:true;index" json:"is_active"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
