package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/dto"
	"github.com/thoufeee/booking-system/repository"
	service "github.com/thoufeee/booking-system/services"
)

// availability handler model
type AvailabilityHandler struct {
	service *service.AvailabilityService
	logger  *slog.Logger
}

func NewAvailabilityHandler(
	svc *service.AvailabilityService,
	logger *slog.Logger,
) *AvailabilityHandler {
	return &AvailabilityHandler{
		service: svc,
		logger:  logger,
	}
}

// helper for uuid
func getUUIDParam(c *gin.Context, key string) (uuid.UUID, error) {
	return uuid.Parse(c.Param(key))
}

// create handler rule
func (h *AvailabilityHandler) CreateRule(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	var req dto.CreateAvailabilityRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid availability rule")
		return
	}

	rule, err := h.service.CreateRule(c.Request.Context(), trainerID, req)
	if err != nil {
		h.logger.ErrorContext(c.Request.Context(), "create availability rule request failed",
			"trainer_id", trainerID,
			"error", err,
		)
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "availability rule created successfully",
		"data":    rule,
	})
}

// list ” ”
func (h *AvailabilityHandler) ListRules(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	rules, err := h.service.ListRules(c.Request.Context(), trainerID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "failed to fetch availability rules")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rules,
	})
}

// update ” ”
func (h *AvailabilityHandler) UpdateRule(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	ruleID, err := getUUIDParam(c, "rule_id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid rule ID")
		return
	}

	var req dto.UpdateAvailabilityRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid availability update")
		return
	}

	rule, err := h.service.UpdateRule(
		c.Request.Context(), trainerID, ruleID, req,
	)
	if err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "availability rule not found")
			return
		}
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "availability rule updated successfully",
		"data":    rule,
	})
}

// create availability exception
func (h *AvailabilityHandler) CreateException(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	ruleID, err := getUUIDParam(c, "rule_id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid rule ID")
		return
	}

	var req dto.CreateAvailabilityExceptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid availability exception")
		return
	}

	exception, err := h.service.CreateException(
		c.Request.Context(), trainerID, ruleID, req,
	)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "availability exception created successfully",
		"data":    exception,
	})
}

// list  ” ”
func (h *AvailabilityHandler) ListExceptions(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	ruleID, err := getUUIDParam(c, "rule_id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid rule ID")
		return
	}

	exceptions, err := h.service.ListExceptions(
		c.Request.Context(), trainerID, ruleID,
	)
	if err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "availability rule not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "failed to fetch exceptions")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    exceptions,
	})
}

// delete ” ”
func (h *AvailabilityHandler) DeleteException(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	ruleID, err := getUUIDParam(c, "rule_id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid rule ID")
		return
	}

	exceptionID, err := getUUIDParam(c, "exception_id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid exception ID")
		return
	}

	if err := h.service.DeleteException(
		c.Request.Context(), trainerID, ruleID, exceptionID,
	); err != nil {
		if repository.IsNotFound(err) {
			respondError(c, http.StatusNotFound, "availability exception not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "failed to delete exception")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "availability exception deleted successfully",
	})
}

// generate slot request
func (h *AvailabilityHandler) GenerateSlots(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	var req dto.GenerateSlotsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid generation request")
		return
	}

	count, err := h.service.GenerateSlots(
		c.Request.Context(), trainerID, req,
	)
	if err != nil {
		h.logger.ErrorContext(c.Request.Context(), "session generation request failed",
			"trainer_id", trainerID,
			"error", err,
		)
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":              true,
		"message":              "session generation completed",
		"generated_candidates": count,
	})
}

// list ” ”
func (h *AvailabilityHandler) ListSlots(c *gin.Context) {
	trainerID, err := getTrainerID(c)
	if err != nil {
		respondError(c, http.StatusForbidden, err.Error())
		return
	}

	var req dto.GenerateSlotsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		respondError(c, http.StatusBadRequest, "from_date and to_date are required")
		return
	}

	slots, err := h.service.ListSlots(
		c.Request.Context(), trainerID, req,
	)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    slots,
	})
}
