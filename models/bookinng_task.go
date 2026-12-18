package models

import (
	"time"

	"github.com/google/uuid"
)

// constants for tracking payments
const (
	TaskPaymentExpiry        = "PAYMENT_EXPIRY"
	TaskSubscriptionReminder = "SUBSCRIPTION_REMINDER"
	TaskSubscriptionExpiry   = "SUBSCRIPTION_EXPIRY"

	TaskPending    = "PENDING"
	TaskProcessing = "PROCESSING"
	TaskCompleted  = "COMPLETED"
	TaskFailed     = "FAILED"
)

// to track bookings
type BookingTask struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	BookingID uuid.UUID `gorm:"type:uuid;not null;index"`

	TaskType string `gorm:"type:varchar(50);not null;index"`

	// Used to prevent duplicate tasks for the same booking
	IdempotencyKey string `gorm:"type:varchar(200);not null;uniqueIndex"`

	RunAt time.Time `gorm:"type:timestamptz;not null;index"`

	Status      string `gorm:"type:varchar(30);not null;default:PENDING;index"`
	Attempts    int    `gorm:"not null;default:0"`
	MaxAttempts int    `gorm:"not null;default:5"`

	LastError string `gorm:"type:text"`

	LockedAt    *time.Time `gorm:"type:timestamptz"`
	CompletedAt *time.Time `gorm:"type:timestamptz"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
