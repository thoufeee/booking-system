package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// consts
const (
	BookingPendingPayment = "PENDING_PAYMENT"
	BookingConfirmed      = "CONFIRMED"
	BookingCompleted      = "COMPLETED"
	BookingCancelled      = "CANCELLED"
	BookingExpired        = "EXPIRED"

	BookingSessionReserved  = "RESERVED"
	BookingSessionCompleted = "COMPLETED"
	BookingSessionCancelled = "CANCELLED"
	BookingSessionNoShow    = "NO_SHOW"
)

// booking model
type Booking struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	TrainerID uuid.UUID `gorm:"type:uuid;not null;index" json:"trainer_id"`
	ServiceID uuid.UUID `gorm:"type:uuid;not null;index" json:"service_id"`

	// Service information is snapshotted so later service edits
	ServiceNameSnapshot    string `gorm:"type:varchar(150);not null" json:"service_name"`
	SpecializationSnapshot string `gorm:"type:varchar(150);not null" json:"specialization"`
	ServiceImageSnapshot   string `gorm:"type:text" json:"service_image,omitempty"`

	MonthlyPricePaise int64  `gorm:"not null" json:"monthly_price_paise"`
	Currency          string `gorm:"type:varchar(3);not null;default:INR" json:"currency"`

	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null" json:"period_end"`

	Status        string `gorm:"type:varchar(30);not null;index" json:"status"`
	PaymentStatus string `gorm:"type:varchar(30);not null;default:PENDING" json:"payment_status"`
	PaymentRef    string `gorm:"type:varchar(255)" json:"payment_ref,omitempty"`

	CancelledAt  *time.Time `json:"cancelled_at,omitempty"`
	CancelReason string     `gorm:"type:text" json:"cancel_reason,omitempty"`

	Sessions []BookingSession `gorm:"foreignKey:BookingID" json:"sessions,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
