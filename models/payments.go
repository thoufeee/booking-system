package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// payment model
type Payment struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	BookingID uuid.UUID `gorm:"type:uuid;not null;index" json:"booking_id"`

	Amount   float64 `gorm:"type:numeric(10,2);not null" json:"amount"`
	Currency string  `gorm:"type:varchar(3);not null" json:"currency"`

	// Billing period covered by this payment
	BillingPeriodStart time.Time `gorm:"type:date;not null" json:"billing_period_start"`
	BillingPeriodEnd   time.Time `gorm:"type:date;not null" json:"billing_period_end"`

	Provider          string `gorm:"type:varchar(50)" json:"provider"`
	ProviderPaymentID string `gorm:"type:varchar(255);uniqueIndex" json:"provider_payment_id,omitempty"`

	Status string `gorm:"type:varchar(20);not null;default:PENDING;index" json:"status"`

	PaidAt *time.Time `json:"paid_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
