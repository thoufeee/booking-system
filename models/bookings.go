package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// booking model
type Booking struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	TrainerID uuid.UUID `gorm:"type:uuid;not null;index" json:"trainer_id"`
	ServiceID uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`

	// Historical snapshots
	ServiceNameSnapshot    string  `gorm:"type:varchar(150);not null" json:"service_name"`
	SpecializationSnapshot string  `gorm:"type:varchar(100);not null" json:"specialization"`
	MonthlyPriceSnapshot   float64 `gorm:"type:numeric(10,2);not null" json:"monthly_price"`
	Currency               string  `gorm:"type:varchar(3);not null" json:"currency"`

	// Subscription period
	StartDate       time.Time  `gorm:"type:date;not null" json:"start_date"`
	EndDate         time.Time  `gorm:"type:date;not null" json:"end_date"`
	NextBillingDate *time.Time `gorm:"type:date" json:"next_billing_date"`

	Status string `gorm:"type:varchar(30);not null;default:PENDING_PAYMENT;index" json:"status"`

	// Cancellation information
	CancelledBy        string     `gorm:"type:varchar(20)" json:"cancelled_by,omitempty"`
	CancellationReason string     `gorm:"type:text" json:"cancellation_reason,omitempty"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
