package dto

//  for  creation service
type CreateTrainerServiceRequest struct {
	Name              string `form:"name" binding:"required,min=3,max=150"`
	Description       string `form:"description" binding:"max=2000"`
	Specialization    string `form:"specialization" binding:"required,max=100"`
	MonthlyPricePaise int64  `form:"monthly_price_paise" binding:"required,gt=0"`
	Currency          string `form:"currency"`
}

// update ' '
type UpdateTrainerServiceRequest struct {
	Name              string `form:"name" binding:"required,min=3,max=150"`
	Description       string `form:"description" binding:"max=2000"`
	Specialization    string `form:"specialization" binding:"required,max=100"`
	MonthlyPricePaise int64  `form:"monthly_price_paise" binding:"required,gt=0"`
	Currency          string `form:"currency"`
}

type UpdateTrainerServiceStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// repsonse
type TrainerServiceResponse struct {
	ID                string `json:"id"`
	TrainerID         string `json:"trainer_id"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Specialization    string `json:"specialization"`
	MonthlyPricePaise int64  `json:"monthly_price_paise"`
	Currency          string `json:"currency"`
	ImageURL          string `json:"image_url"`
	IsActive          bool   `json:"is_active"`
}
