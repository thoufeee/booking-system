package dto

// create bookig
type CreateMonthlyBookingRequest struct {
	ServiceID      string   `json:"service_id" binding:"required,uuid"`
	PeriodStart    string   `json:"period_start" binding:"required"`
	SessionSlotIDs []string `json:"session_slot_ids" binding:"required,min=1,dive,uuid"`
}

// response
type BookingResponse struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	TrainerID string `json:"trainer_id"`
	ServiceID string `json:"service_id"`

	ServiceName    string `json:"service_name"`
	Specialization string `json:"specialization"`
	ServiceImage   string `json:"service_image,omitempty"`

	MonthlyPricePaise int64  `json:"monthly_price_paise"`
	Currency          string `json:"currency"`

	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`

	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`

	Sessions []BookingSessionResponse `json:"sessions,omitempty"`

	CreatedAt string `json:"created_at"`
}

// session response
type BookingSessionResponse struct {
	ID            string `json:"id"`
	SessionSlotID string `json:"session_slot_id"`
	StartAt       string `json:"start_at"`
	EndAt         string `json:"end_at"`
	Status        string `json:"status"`
}
