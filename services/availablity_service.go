package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/thoufeee/booking-system/dto"
	"github.com/thoufeee/booking-system/models"
	"github.com/thoufeee/booking-system/repository"
)

// service model
type AvailabilityService struct {
	repo   *repository.AvailabilityRepository
	logger *slog.Logger
}

func NewAvailabilityService(
	repo *repository.AvailabilityRepository,
	logger *slog.Logger,
) *AvailabilityService {
	return &AvailabilityService{
		repo:   repo,
		logger: logger,
	}
}

// time fromats
const dateLayout = "2006-01-02"
const timeLayout = "15:04"

// parsing date based on loaction
func parseDate(value string, location *time.Location) (time.Time, error) {
	result, err := time.ParseInLocation(dateLayout, value, location)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q; expected YYYY-MM-DD", value)
	}

	return result, nil
}

// parse date
func parseClock(value string, location *time.Location) (time.Time, error) {
	parsed, err := time.Parse(timeLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid time %q; expected HH:MM", value)
	}

	return time.Date(
		2000, 1, 1,
		parsed.Hour(), parsed.Minute(), 0, 0,
		location,
	), nil
}

// validate time
func validateTimeRange(start, end time.Time) error {
	startMinutes := start.Hour()*60 + start.Minute()
	endMinutes := end.Hour()*60 + end.Minute()

	if startMinutes >= endMinutes {
		return fmt.Errorf("start time must be earlier than end time")
	}

	return nil
}

// create availablity rule
func (s *AvailabilityService) CreateRule(
	ctx context.Context,
	trainerID uuid.UUID,
	req dto.CreateAvailabilityRuleRequest,
) (*models.AvailabilityRule, error) {

	serviceID, err := uuid.Parse(req.ServiceID)
	if err != nil {
		return nil, fmt.Errorf("invalid service ID")
	}

	if _, err := s.repo.GetActiveService(ctx, serviceID, trainerID); err != nil {
		return nil, fmt.Errorf("active trainer service not found")
	}

	location, err := time.LoadLocation(req.Timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid timezone")
	}

	start, err := parseClock(req.StartTime, location)
	if err != nil {
		return nil, err
	}

	end, err := parseClock(req.EndTime, location)
	if err != nil {
		return nil, err
	}

	if err := validateTimeRange(start, end); err != nil {
		return nil, err
	}

	if req.DayOfWeek < 0 || req.DayOfWeek > 6 {
		return nil, fmt.Errorf("day of week must be between 0 and 6")
	}

	if req.Capacity < 1 {
		return nil, fmt.Errorf("capacity must be at least 1")
	}

	effectiveFrom, err := parseDate(req.EffectiveFrom, location)
	if err != nil {
		return nil, err
	}

	var effectiveUntil *time.Time

	if req.EffectiveUntil != "" {
		value, err := parseDate(req.EffectiveUntil, location)
		if err != nil {
			return nil, err
		}

		if value.Before(effectiveFrom) {
			return nil, fmt.Errorf("effective_until cannot be before effective_from")
		}

		effectiveUntil = &value
	}

	rule := &models.AvailabilityRule{
		ID:             uuid.New(),
		TrainerID:      trainerID,
		ServiceID:      serviceID,
		DayOfWeek:      req.DayOfWeek,
		StartTime:      start,
		EndTime:        end,
		Timezone:       req.Timezone,
		Capacity:       req.Capacity,
		EffectiveFrom:  effectiveFrom,
		EffectiveUntil: effectiveUntil,
		IsActive:       true,
	}

	if err := s.repo.CreateRule(ctx, rule); err != nil {
		s.logger.ErrorContext(ctx, "availability rule creation failed",
			"trainer_id", trainerID,
			"service_id", serviceID,
			"error", err,
		)

		return nil, fmt.Errorf("failed to create availability rule: %w", err)
	}

	s.logger.InfoContext(ctx, "availability rule created",
		"rule_id", rule.ID,
		"trainer_id", trainerID,
		"service_id", serviceID,
		"day_of_week", rule.DayOfWeek,
		"capacity", rule.Capacity,
	)

	return rule, nil
}

// list ” ”
func (s *AvailabilityService) ListRules(
	ctx context.Context,
	trainerID uuid.UUID,
) ([]models.AvailabilityRule, error) {

	rules, err := s.repo.ListRules(ctx, trainerID)
	if err != nil {
		s.logger.ErrorContext(ctx, "availability rules fetch failed",
			"trainer_id", trainerID,
			"error", err,
		)
		return nil, err
	}

	return rules, nil
}

// update ” ”
func (s *AvailabilityService) UpdateRule(
	ctx context.Context,
	trainerID, ruleID uuid.UUID,
	req dto.UpdateAvailabilityRuleRequest,
) (*models.AvailabilityRule, error) {

	rule, err := s.repo.GetRule(ctx, ruleID, trainerID)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(rule.Timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid stored timezone: %w", err)
	}

	start, err := parseClock(req.StartTime, location)
	if err != nil {
		return nil, err
	}

	end, err := parseClock(req.EndTime, location)
	if err != nil {
		return nil, err
	}

	if err := validateTimeRange(start, end); err != nil {
		return nil, err
	}

	if req.Capacity < 1 {
		return nil, fmt.Errorf("capacity must be at least 1")
	}

	var effectiveUntil *time.Time

	if req.EffectiveUntil != "" {
		value, err := parseDate(req.EffectiveUntil, location)
		if err != nil {
			return nil, err
		}

		if value.Before(rule.EffectiveFrom) {
			return nil, fmt.Errorf("effective_until cannot be before effective_from")
		}

		effectiveUntil = &value
	}

	rule.StartTime = start
	rule.EndTime = end
	rule.Capacity = req.Capacity
	rule.EffectiveUntil = effectiveUntil

	if req.IsActive != nil {
		rule.IsActive = *req.IsActive
	}

	if err := s.repo.UpdateRule(ctx, rule); err != nil {
		s.logger.ErrorContext(ctx, "availability rule update failed",
			"rule_id", ruleID,
			"trainer_id", trainerID,
			"error", err,
		)
		return nil, err
	}

	s.logger.InfoContext(ctx, "availability rule updated",
		"rule_id", ruleID,
		"trainer_id", trainerID,
	)

	return rule, nil
}

// create avaliablity exception
func (s *AvailabilityService) CreateException(
	ctx context.Context,
	trainerID, ruleID uuid.UUID,
	req dto.CreateAvailabilityExceptionRequest,
) (*models.AvailabilityException, error) {

	rule, err := s.repo.GetRule(ctx, ruleID, trainerID)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(rule.Timezone)
	if err != nil {
		return nil, fmt.Errorf("invalid stored timezone")
	}

	date, err := parseDate(req.Date, location)
	if err != nil {
		return nil, err
	}

	if date.Before(rule.EffectiveFrom) ||
		(rule.EffectiveUntil != nil && date.After(*rule.EffectiveUntil)) {
		return nil, fmt.Errorf("exception date is outside the rule's effective period")
	}

	exception := &models.AvailabilityException{
		ID:        uuid.New(),
		TrainerID: trainerID,
		RuleID:    ruleID,
		Date:      date,
		IsBlocked: req.IsBlocked,
		Reason:    strings.TrimSpace(req.Reason),
	}

	if !req.IsBlocked {
		start, err := parseClock(req.StartTime, location)
		if err != nil {
			return nil, err
		}

		end, err := parseClock(req.EndTime, location)
		if err != nil {
			return nil, err
		}

		if err := validateTimeRange(start, end); err != nil {
			return nil, err
		}

		exception.StartTime = &start
		exception.EndTime = &end
	}

	if err := s.repo.CreateException(ctx, exception); err != nil {
		s.logger.ErrorContext(ctx, "availability exception creation failed",
			"rule_id", ruleID,
			"trainer_id", trainerID,
			"date", req.Date,
			"error", err,
		)
		return nil, fmt.Errorf("failed to create availability exception: %w", err)
	}

	s.logger.InfoContext(ctx, "availability exception created",
		"exception_id", exception.ID,
		"rule_id", ruleID,
		"trainer_id", trainerID,
		"date", req.Date,
		"is_blocked", req.IsBlocked,
	)

	return exception, nil
}

// list ” ”
func (s *AvailabilityService) ListExceptions(
	ctx context.Context,
	trainerID, ruleID uuid.UUID,
) ([]models.AvailabilityException, error) {

	if _, err := s.repo.GetRule(ctx, ruleID, trainerID); err != nil {
		return nil, err
	}

	return s.repo.ListExceptions(ctx, ruleID, trainerID)
}

// delete ” ”
func (s *AvailabilityService) DeleteException(
	ctx context.Context,
	trainerID, ruleID, exceptionID uuid.UUID,
) error {

	if _, err := s.repo.GetRule(ctx, ruleID, trainerID); err != nil {
		return err
	}

	if err := s.repo.DeleteException(
		ctx, exceptionID, ruleID, trainerID,
	); err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "availability exception deleted",
		"exception_id", exceptionID,
		"rule_id", ruleID,
		"trainer_id", trainerID,
	)

	return nil
}

// generate slot
func (s *AvailabilityService) GenerateSlots(
	ctx context.Context,
	trainerID uuid.UUID,
	req dto.GenerateSlotsRequest,
) (int, error) {

	// Use UTC for initial parsing. Each rule's own timezone
	// is used when calculating its actual session timestamps
	fromDate, err := time.Parse(dateLayout, req.FromDate)
	if err != nil {
		return 0, fmt.Errorf("invalid from_date")
	}

	toDate, err := time.Parse(dateLayout, req.ToDate)
	if err != nil {
		return 0, fmt.Errorf("invalid to_date")
	}

	if toDate.Before(fromDate) {
		return 0, fmt.Errorf("to_date cannot be before from_date")
	}

	days := int(toDate.Sub(fromDate).Hours()/24) + 1
	if days > 90 {
		return 0, fmt.Errorf("maximum generation range is 90 days")
	}

	rules, err := s.repo.ListRules(ctx, trainerID)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch availability rules: %w", err)
	}

	generatedCount := 0

	for _, rule := range rules {
		if err := ctx.Err(); err != nil {
			return generatedCount, err
		}

		if !rule.IsActive {
			continue
		}

		// Don't generate slots for a service that is no longer active.
		if _, err := s.repo.GetActiveService(
			ctx, rule.ServiceID, trainerID,
		); err != nil {
			s.logger.WarnContext(ctx, "skipping availability rule for inactive service",
				"rule_id", rule.ID,
				"service_id", rule.ServiceID,
			)
			continue
		}

		location, err := time.LoadLocation(rule.Timezone)
		if err != nil {
			s.logger.ErrorContext(ctx, "invalid availability timezone",
				"rule_id", rule.ID,
				"timezone", rule.Timezone,
				"error", err,
			)
			return generatedCount, err
		}

		localFrom := time.Date(
			fromDate.Year(), fromDate.Month(), fromDate.Day(),
			0, 0, 0, 0, location,
		)

		localTo := time.Date(
			toDate.Year(), toDate.Month(), toDate.Day(),
			0, 0, 0, 0, location,
		)

		exceptions, err := s.repo.GetExceptionsInRange(
			ctx, rule.ID, req.FromDate, req.ToDate,
		)
		if err != nil {
			return generatedCount, fmt.Errorf(
				"failed to fetch exceptions for rule %s: %w",
				rule.ID, err,
			)
		}

		exceptionMap := make(map[string]models.AvailabilityException)

		for _, exception := range exceptions {
			exceptionMap[exception.Date.Format(dateLayout)] = exception
		}

		slots := make([]models.SessionSlot, 0)

		for current := localFrom; !current.After(localTo); current = current.AddDate(0, 0, 1) {
			if current.Before(rule.EffectiveFrom) {
				continue
			}

			if rule.EffectiveUntil != nil && current.After(*rule.EffectiveUntil) {
				continue
			}

			if int(current.Weekday()) != rule.DayOfWeek {
				continue
			}

			dateKey := current.Format(dateLayout)

			startClock := rule.StartTime
			endClock := rule.EndTime

			if exception, exists := exceptionMap[dateKey]; exists {
				if exception.IsBlocked {
					continue
				}

				if exception.StartTime == nil || exception.EndTime == nil {
					return generatedCount, fmt.Errorf(
						"exception for %s has invalid replacement times",
						dateKey,
					)
				}

				startClock = *exception.StartTime
				endClock = *exception.EndTime
			}

			startAt := time.Date(
				current.Year(), current.Month(), current.Day(),
				startClock.Hour(), startClock.Minute(), 0, 0,
				location,
			)

			endAt := time.Date(
				current.Year(), current.Month(), current.Day(),
				endClock.Hour(), endClock.Minute(), 0, 0,
				location,
			)

			if !endAt.After(startAt) {
				return generatedCount, fmt.Errorf(
					"invalid session time range for rule %s on %s",
					rule.ID, dateKey,
				)
			}

			slots = append(slots, models.SessionSlot{
				ID:                 uuid.New(),
				TrainerID:          trainerID,
				ServiceID:          rule.ServiceID,
				AvailabilityRuleID: rule.ID,
				SessionDate:        current,
				StartAt:            startAt.UTC(),
				EndAt:              endAt.UTC(),
				Capacity:           rule.Capacity,
				ReservedCount:      0,
				Status:             "AVAILABLE",
			})
		}

		if err := s.repo.CreateSlots(ctx, slots); err != nil {
			s.logger.ErrorContext(ctx, "session slot generation failed",
				"rule_id", rule.ID,
				"trainer_id", trainerID,
				"error", err,
			)
			return generatedCount, err
		}

		generatedCount += len(slots)
	}

	s.logger.InfoContext(ctx, "session slot generation completed",
		"trainer_id", trainerID,
		"from_date", req.FromDate,
		"to_date", req.ToDate,
		"generated_candidates", generatedCount,
	)

	return generatedCount, nil
}

// list slots
func (s *AvailabilityService) ListSlots(
	ctx context.Context,
	trainerID uuid.UUID,
	req dto.GenerateSlotsRequest,
) ([]models.SessionSlot, error) {

	fromDate, err := time.Parse(dateLayout, req.FromDate)
	if err != nil {
		return nil, fmt.Errorf("invalid from_date")
	}

	toDate, err := time.Parse(dateLayout, req.ToDate)
	if err != nil {
		return nil, fmt.Errorf("invalid to_date")
	}

	if toDate.Before(fromDate) {
		return nil, fmt.Errorf("to_date cannot be before from_date")
	}

	if toDate.Sub(fromDate) > 90*24*time.Hour {
		return nil, fmt.Errorf("maximum query range is 90 days")
	}

	slots, err := s.repo.ListSlots(
		ctx, trainerID, req.FromDate, req.ToDate,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "session slots fetch failed",
			"trainer_id", trainerID,
			"error", err,
		)
		return nil, err
	}

	return slots, nil
}
