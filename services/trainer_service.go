package service

import (
	"context"
	"fmt"
	"log/slog"
	"mime/multipart"
	"strings"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/dto"
	"github.com/thoufeee/booking-system/models"
	"github.com/thoufeee/booking-system/repository"
	"github.com/thoufeee/booking-system/storage"
)

// trainer service model

type TrainerServiceService struct {
	repo    *repository.TrainerServiceRepository
	storage storage.ImageStorage
	logger  *slog.Logger
}

func NewTrainerServiceService(
	repo *repository.TrainerServiceRepository,
	imageStorage storage.ImageStorage,
	logger *slog.Logger,
) *TrainerServiceService {
	return &TrainerServiceService{
		repo:    repo,
		storage: imageStorage,
		logger:  logger,
	}
}

// create
func (s *TrainerServiceService) Create(
	ctx context.Context,
	trainerID uuid.UUID,
	req dto.CreateTrainerServiceRequest,
	image multipart.File,
	header *multipart.FileHeader,
) (*models.TrainerService, error) {

	if err := validateServiceInput(
		req.Name,
		req.Specialization,
		req.MonthlyPricePaise,
		req.Currency,
	); err != nil {
		return nil, err
	}

	var imageURL, imageKey string

	if header != nil {
		var err error

		imageURL, imageKey, err = s.storage.Upload(ctx, image, header)
		if err != nil {
			s.logger.ErrorContext(ctx, "service image upload failed",
				"trainer_id", trainerID,
				"error", err,
			)
			return nil, fmt.Errorf("image upload failed: %w", err)
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "INR"
	}

	service := &models.TrainerService{
		ID:                uuid.New(),
		TrainerID:         trainerID,
		Name:              strings.TrimSpace(req.Name),
		Description:       strings.TrimSpace(req.Description),
		Specialization:    strings.TrimSpace(req.Specialization),
		MonthlyPricePaise: req.MonthlyPricePaise,
		Currency:          currency,
		ImageURL:          imageURL,
		ImageKey:          imageKey,
		IsActive:          true,
	}

	if err := s.repo.Create(ctx, service); err != nil {
		if imageKey != "" {
			if deleteErr := s.storage.Delete(ctx, imageKey); deleteErr != nil {
				s.logger.ErrorContext(ctx, "failed to clean up uploaded image",
					"image_key", imageKey,
					"error", deleteErr,
				)
			}
		}

		s.logger.ErrorContext(ctx, "trainer service creation failed",
			"trainer_id", trainerID,
			"error", err,
		)

		return nil, fmt.Errorf("failed to create trainer service: %w", err)
	}

	s.logger.InfoContext(ctx, "trainer service created",
		"service_id", service.ID,
		"trainer_id", trainerID,
		"specialization", service.Specialization,
		"monthly_price_paise", service.MonthlyPricePaise,
	)

	return service, nil
}

// get by id
func (s *TrainerServiceService) GetByID(
	ctx context.Context,
	trainerID uuid.UUID,
	serviceID uuid.UUID,
) (*models.TrainerService, error) {

	service, err := s.repo.GetByID(ctx, serviceID, trainerID)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to get trainer service",
			"service_id", serviceID,
			"trainer_id", trainerID,
			"error", err,
		)
		return nil, err
	}

	return service, nil
}

// list all
func (s *TrainerServiceService) List(
	ctx context.Context,
	trainerID uuid.UUID,
) ([]models.TrainerService, error) {

	services, err := s.repo.ListByTrainer(ctx, trainerID)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to list trainer services",
			"trainer_id", trainerID,
			"error", err,
		)
		return nil, err
	}

	return services, nil
}

// update
func (s *TrainerServiceService) Update(
	ctx context.Context,
	trainerID uuid.UUID,
	serviceID uuid.UUID,
	req dto.UpdateTrainerServiceRequest,
	image multipart.File,
	header *multipart.FileHeader,
) (*models.TrainerService, error) {

	if err := validateServiceInput(
		req.Name,
		req.Specialization,
		req.MonthlyPricePaise,
		req.Currency,
	); err != nil {
		return nil, err
	}

	service, err := s.repo.GetByID(ctx, serviceID, trainerID)
	if err != nil {
		return nil, err
	}

	oldImageKey := service.ImageKey

	var newImageURL, newImageKey string

	if header != nil {
		newImageURL, newImageKey, err = s.storage.Upload(ctx, image, header)
		if err != nil {
			s.logger.ErrorContext(ctx, "service image replacement failed",
				"service_id", serviceID,
				"error", err,
			)
			return nil, fmt.Errorf("image upload failed: %w", err)
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "INR"
	}

	service.Name = strings.TrimSpace(req.Name)
	service.Description = strings.TrimSpace(req.Description)
	service.Specialization = strings.TrimSpace(req.Specialization)
	service.MonthlyPricePaise = req.MonthlyPricePaise
	service.Currency = currency

	if header != nil {
		service.ImageURL = newImageURL
		service.ImageKey = newImageKey
	}

	if err := s.repo.Update(ctx, service); err != nil {
		if newImageKey != "" {
			if deleteErr := s.storage.Delete(ctx, newImageKey); deleteErr != nil {
				s.logger.ErrorContext(ctx, "failed to clean up replacement image",
					"image_key", newImageKey,
					"error", deleteErr,
				)
			}
		}

		s.logger.ErrorContext(ctx, "trainer service update failed",
			"service_id", serviceID,
			"trainer_id", trainerID,
			"error", err,
		)

		return nil, fmt.Errorf("failed to update trainer service: %w", err)
	}

	if newImageKey != "" && oldImageKey != "" {
		if err := s.storage.Delete(ctx, oldImageKey); err != nil {
			s.logger.WarnContext(ctx, "old service image could not be deleted",
				"image_key", oldImageKey,
				"error", err,
			)
		}
	}

	s.logger.InfoContext(ctx, "trainer service updated",
		"service_id", service.ID,
		"trainer_id", trainerID,
	)

	return service, nil
}

// update status by id
func (s *TrainerServiceService) UpdateStatus(
	ctx context.Context,
	trainerID uuid.UUID,
	serviceID uuid.UUID,
	isActive bool,
) error {

	service, err := s.repo.GetByID(ctx, serviceID, trainerID)
	if err != nil {
		return err
	}

	service.IsActive = isActive

	if err := s.repo.Update(ctx, service); err != nil {
		s.logger.ErrorContext(ctx, "trainer service status update failed",
			"service_id", serviceID,
			"error", err,
		)
		return err
	}

	s.logger.InfoContext(ctx, "trainer service status changed",
		"service_id", serviceID,
		"trainer_id", trainerID,
		"is_active", isActive,
	)

	return nil
}

// delete
func (s *TrainerServiceService) Delete(
	ctx context.Context,
	trainerID uuid.UUID,
	serviceID uuid.UUID,
) error {

	service, err := s.repo.GetByID(ctx, serviceID, trainerID)
	if err != nil {
		return err
	}

	hasBookings, err := s.repo.HasBookings(ctx, serviceID)
	if err != nil {
		return err
	}

	if hasBookings {
		return fmt.Errorf("service has booking history; deactivate it instead")
	}

	if err := s.repo.Delete(ctx, serviceID, trainerID); err != nil {
		s.logger.ErrorContext(ctx, "trainer service deletion failed",
			"service_id", serviceID,
			"error", err,
		)
		return err
	}

	if service.ImageKey != "" {
		if err := s.storage.Delete(ctx, service.ImageKey); err != nil {
			s.logger.WarnContext(ctx, "service deleted but image cleanup failed",
				"image_key", service.ImageKey,
				"error", err,
			)
		}
	}

	s.logger.InfoContext(ctx, "trainer service deleted",
		"service_id", serviceID,
		"trainer_id", trainerID,
	)

	return nil
}

// validater
func validateServiceInput(
	name string,
	specialization string,
	price int64,
	currency string,
) error {

	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("service name is required")
	}

	if strings.TrimSpace(specialization) == "" {
		return fmt.Errorf("specialization is required")
	}

	if price <= 0 {
		return fmt.Errorf("monthly price must be greater than zero")
	}

	if currency != "" && len(strings.TrimSpace(currency)) != 3 {
		return fmt.Errorf("currency must be a three-letter code")
	}

	return nil
}
