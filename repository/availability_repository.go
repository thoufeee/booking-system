package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// repo model
type AvailabilityRepository struct {
	DB *gorm.DB
}

func NewAvailabilityRepository(db *gorm.DB) *AvailabilityRepository {
	return &AvailabilityRepository{DB: db}
}

// get services (active)
func (r *AvailabilityRepository) GetActiveService(
	ctx context.Context,
	serviceID uuid.UUID,
	trainerID uuid.UUID,
) (*models.TrainerService, error) {

	var service models.TrainerService

	err := r.DB.WithContext(ctx).
		Where(
			"id = ? AND trainer_id = ? AND is_active = ?",
			serviceID, trainerID, true,
		).
		First(&service).Error

	if err != nil {
		return nil, err
	}

	return &service, nil
}

// create  availablity rule
func (r *AvailabilityRepository) CreateRule(
	ctx context.Context,
	rule *models.AvailabilityRule,
) error {
	return r.DB.WithContext(ctx).Create(rule).Error
}

// get ” ”
func (r *AvailabilityRepository) GetRule(
	ctx context.Context,
	ruleID uuid.UUID,
	trainerID uuid.UUID,
) (*models.AvailabilityRule, error) {

	var rule models.AvailabilityRule

	err := r.DB.WithContext(ctx).
		Where("id = ? AND trainer_id = ?", ruleID, trainerID).
		First(&rule).Error

	if err != nil {
		return nil, err
	}

	return &rule, nil
}

// list ” ”
func (r *AvailabilityRepository) ListRules(
	ctx context.Context,
	trainerID uuid.UUID,
) ([]models.AvailabilityRule, error) {

	var rules []models.AvailabilityRule

	err := r.DB.WithContext(ctx).
		Where("trainer_id = ?", trainerID).
		Order("day_of_week ASC, start_time ASC").
		Find(&rules).Error

	return rules, err
}

// update ” ”
func (r *AvailabilityRepository) UpdateRule(
	ctx context.Context,
	rule *models.AvailabilityRule,
) error {
	return r.DB.WithContext(ctx).Save(rule).Error
}

// create availablity  exception
func (r *AvailabilityRepository) CreateException(
	ctx context.Context,
	exception *models.AvailabilityException,
) error {
	return r.DB.WithContext(ctx).Create(exception).Error
}

// list ” ”
func (r *AvailabilityRepository) ListExceptions(
	ctx context.Context,
	ruleID uuid.UUID,
	trainerID uuid.UUID,
) ([]models.AvailabilityException, error) {

	var exceptions []models.AvailabilityException

	err := r.DB.WithContext(ctx).
		Where("rule_id = ? AND trainer_id = ?", ruleID, trainerID).
		Order("date ASC").
		Find(&exceptions).Error

	return exceptions, err
}

// get ” ” (based on date)
func (r *AvailabilityRepository) GetExceptionsInRange(
	ctx context.Context,
	ruleID uuid.UUID,
	fromDate, toDate string,
) ([]models.AvailabilityException, error) {

	var exceptions []models.AvailabilityException

	err := r.DB.WithContext(ctx).
		Where(
			"rule_id = ? AND date >= ? AND date <= ?",
			ruleID, fromDate, toDate,
		).
		Find(&exceptions).Error

	return exceptions, err
}

// delete ” ”
func (r *AvailabilityRepository) DeleteException(
	ctx context.Context,
	exceptionID uuid.UUID,
	ruleID uuid.UUID,
	trainerID uuid.UUID,
) error {

	result := r.DB.WithContext(ctx).
		Where(
			"id = ? AND rule_id = ? AND trainer_id = ?",
			exceptionID, ruleID, trainerID,
		).
		Delete(&models.AvailabilityException{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// CreateSlots is idempotent
func (r *AvailabilityRepository) CreateSlots(
	ctx context.Context,
	slots []models.SessionSlot,
) error {

	if len(slots) == 0 {
		return nil
	}

	return r.DB.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "availability_rule_id"},
				{Name: "session_date"},
			},
			DoNothing: true,
		}).
		CreateInBatches(&slots, 100).Error
}

// list slot
func (r *AvailabilityRepository) ListSlots(
	ctx context.Context,
	trainerID uuid.UUID,
	fromDate, toDate string,
) ([]models.SessionSlot, error) {

	var slots []models.SessionSlot

	err := r.DB.WithContext(ctx).
		Where(
			"trainer_id = ? AND session_date >= ? AND session_date <= ?",
			trainerID, fromDate, toDate,
		).
		Order("start_at ASC").
		Find(&slots).Error

	return slots, err
}
