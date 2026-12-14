package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/models"

	"gorm.io/gorm"
)

// model for trainer service repo
type TrainerServiceRepository struct {
	DB *gorm.DB
}

func NewTrainerServiceRepository(db *gorm.DB) *TrainerServiceRepository {
	return &TrainerServiceRepository{DB: db}
}

// create
func (r *TrainerServiceRepository) Create(
	ctx context.Context,
	service *models.TrainerService,
) error {
	return r.DB.WithContext(ctx).Create(service).Error
}

// get by id
func (r *TrainerServiceRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
	trainerID uuid.UUID,
) (*models.TrainerService, error) {

	var service models.TrainerService

	err := r.DB.WithContext(ctx).
		Where("id = ? AND trainer_id = ?", id, trainerID).
		First(&service).Error

	if err != nil {
		return nil, err
	}

	return &service, nil
}

// trainer id
func (r *TrainerServiceRepository) ListByTrainer(
	ctx context.Context,
	trainerID uuid.UUID,
) ([]models.TrainerService, error) {

	var services []models.TrainerService

	err := r.DB.WithContext(ctx).
		Where("trainer_id = ?", trainerID).
		Order("created_at DESC").
		Find(&services).Error

	return services, err
}

// update
func (r *TrainerServiceRepository) Update(
	ctx context.Context,
	service *models.TrainerService,
) error {
	return r.DB.WithContext(ctx).Save(service).Error
}

// check booking
func (r *TrainerServiceRepository) HasBookings(
	ctx context.Context,
	serviceID uuid.UUID,
) (bool, error) {

	var count int64

	err := r.DB.WithContext(ctx).
		Model(&models.Booking{}).
		Where("service_id = ?", serviceID).
		Count(&count).Error

	return count > 0, err
}

// delete
func (r *TrainerServiceRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
	trainerID uuid.UUID,
) error {

	result := r.DB.WithContext(ctx).
		Where("id = ? AND trainer_id = ?", id, trainerID).
		Delete(&models.TrainerService{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// not found error
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
