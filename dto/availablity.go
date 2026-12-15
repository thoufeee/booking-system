package dto

// creating
type CreateAvailabilityRuleRequest struct {
	ServiceID      string `json:"service_id" binding:"required,uuid"`
	DayOfWeek      int    `json:"day_of_week" binding:"min=0,max=6"`
	StartTime      string `json:"start_time" binding:"required"`
	EndTime        string `json:"end_time" binding:"required"`
	Timezone       string `json:"timezone" binding:"required"`
	Capacity       int    `json:"capacity" binding:"required,min=1"`
	EffectiveFrom  string `json:"effective_from" binding:"required"`
	EffectiveUntil string `json:"effective_until"`
}

// update
type UpdateAvailabilityRuleRequest struct {
	StartTime      string `json:"start_time" binding:"required"`
	EndTime        string `json:"end_time" binding:"required"`
	Capacity       int    `json:"capacity" binding:"required,min=1"`
	EffectiveUntil string `json:"effective_until"`
	IsActive       *bool  `json:"is_active"`
}

// create response
type CreateAvailabilityExceptionRequest struct {
	Date      string `json:"date" binding:"required"`
	IsBlocked bool   `json:"is_blocked"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Reason    string `json:"reason"`
}

// for slot request
type GenerateSlotsRequest struct {
	FromDate string `json:"from_date" binding:"required"`
	ToDate   string `json:"to_date" binding:"required"`
}
