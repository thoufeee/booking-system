package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/dto"
	"github.com/thoufeee/booking-system/repository"
	service "github.com/thoufeee/booking-system/services"
)

// trainer service handler
type TrainerServiceHandler struct {
	service *service.TrainerServiceService
	logger  *slog.Logger
}

func NewTrainerServiceHandler(
	svc *service.TrainerServiceService,
	logger *slog.Logger,
) *TrainerServiceHandler {
	return &TrainerServiceHandler{
		service: svc,
		logger:  logger,
	}
}

// get by id (trainer)
func getTrainerID(c *gin.Context) (uuid.UUID, error) {
	value, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, errors.New("authenticated user ID not found")
	}

	idString, ok := value.(string)
	if !ok {
		return uuid.Nil, errors.New("invalid authenticated user ID")
	}

	id, err := uuid.Parse(idString)
	if err != nil {
		return uuid.Nil, errors.New("invalid authenticated user ID")
	}

	role, exists := c.Get("user_role")
	if !exists || role != "trainer" {
		return uuid.Nil, errors.New("trainer access required")
	}

	return id, nil
}

// get by id (service)
func getServiceID(c *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, errors.New("invalid service ID")
	}

	return id, nil
}

// error
func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"message": message,
	})
}

// create service
func (h *TrainerServiceHandler) Create(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	var req dto.CreateTrainerServiceRequest

	if err := c.ShouldBind(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid service details")
		return
	}

	file, header, err := c.Request.FormFile("image")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		respondError(c, http.StatusBadRequest, "invalid image upload")
		return
	}

	if file != nil {
		defer file.Close()
	}

	result, err := h.service.Create(
		c.Request.Context(),
		trainerID,
		req,
		file,
		header,
	)
	if err != nil {
		h.logger.ErrorContext(c.Request.Context(), "create service request failed",
			"trainer_id", trainerID,
			"error", err,
		)
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "training service created successfully",
		"data":    result,
	})
}

// list service
func (h *TrainerServiceHandler) List(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	result, err := h.service.List(c.Request.Context(), trainerID)
	if err != nil {
		h.logger.ErrorContext(c.Request.Context(), "list services request failed",
			"trainer_id", trainerID,
			"error", err,
		)
		respondError(c, http.StatusInternalServerError, "failed to fetch services")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// get by id (service)
func (h *TrainerServiceHandler) GetByID(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	serviceID, err := getServiceID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.service.GetByID(c.Request.Context(), trainerID, serviceID)
	if err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "training service not found")
			return
		}

		h.logger.ErrorContext(c.Request.Context(), "get service request failed",
			"service_id", serviceID,
			"error", err,
		)
		respondError(c, http.StatusInternalServerError, "failed to fetch service")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    result,
	})
}

// update service
func (h *TrainerServiceHandler) Update(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	serviceID, err := getServiceID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.UpdateTrainerServiceRequest

	if err := c.ShouldBind(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid service details")
		return
	}

	file, header, err := c.Request.FormFile("image")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		respondError(c, http.StatusBadRequest, "invalid image upload")
		return
	}

	if file != nil {
		defer file.Close()
	}

	result, err := h.service.Update(
		c.Request.Context(),
		trainerID,
		serviceID,
		req,
		file,
		header,
	)
	if err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "training service not found")
			return
		}

		h.logger.ErrorContext(c.Request.Context(), "update service request failed",
			"service_id", serviceID,
			"error", err,
		)
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "training service updated successfully",
		"data":    result,
	})
}

// udpate status
func (h *TrainerServiceHandler) UpdateStatus(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	serviceID, err := getServiceID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.UpdateTrainerServiceStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid status request")
		return
	}

	if err := h.service.UpdateStatus(
		c.Request.Context(),
		trainerID,
		serviceID,
		req.IsActive,
	); err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "training service not found")
			return
		}

		h.logger.ErrorContext(c.Request.Context(), "service status update failed",
			"service_id", serviceID,
			"error", err,
		)
		respondError(c, http.StatusInternalServerError, "failed to update service status")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "service status updated successfully",
	})
}

// delete service
func (h *TrainerServiceHandler) Delete(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	serviceID, err := getServiceID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.Delete(c.Request.Context(), trainerID, serviceID); err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "training service not found")
			return
		}

		h.logger.WarnContext(c.Request.Context(), "service deletion rejected",
			"service_id", serviceID,
			"error", err,
		)
		respondError(c, http.StatusConflict, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "training service deleted successfully",
	})
}
