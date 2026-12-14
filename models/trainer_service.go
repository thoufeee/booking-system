package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// model for creating service by trainer
type TrainerService struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TrainerID uuid.UUID `gorm:"type:uuid;not null;index" json:"trainer_id"`

	Name           string `gorm:"type:varchar(150);not null" json:"name"`
	Description    string `gorm:"type:text" json:"description"`
	Specialization string `gorm:"type:varchar(100);not null;index" json:"specialization"`

	MonthlyPricePaise int64  `gorm:"not null" json:"monthly_price_paise"`
	Currency          string `gorm:"type:varchar(3);not null;default:INR" json:"currency"`

	ImageURL string `gorm:"type:text" json:"image_url"`
	ImageKey string `gorm:"type:text" json:"-"`

	IsActive bool `gorm:"not null;default:true;index" json:"is_active"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
