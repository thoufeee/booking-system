package models

import "time"

// consts
const (
	OutboxPending    = "PENDING"
	OutboxProcessing = "PROCESSING"
	OutboxPublished  = "PUBLISHED"
	OutboxFailed     = "FAILED"
)

// bookingoutbox model
type BookingOutboxEvent struct {
	ID             uint   `gorm:"primaryKey"`
	EventID        string `gorm:"type:uuid;not null;uniqueIndex"`
	IdempotencyKey string `gorm:"type:varchar(200);not null;uniqueIndex"`

	Subject   string `gorm:"type:varchar(150);not null;index"`
	EventType string `gorm:"type:varchar(150);not null"`
	Payload   []byte `gorm:"type:jsonb;not null"`

	Status    string `gorm:"type:varchar(30);not null;default:PENDING;index"`
	Attempts  int    `gorm:"not null;default:0"`
	LastError string `gorm:"type:text"`

	NextAttemptAt time.Time  `gorm:"not null;index"`
	LockedAt      *time.Time `gorm:"index"`

	CreatedAt   time.Time
	PublishedAt *time.Time
}
