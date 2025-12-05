package http

import (
	"time"

	"github.com/google/uuid"
)

type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required" example:"Yandex Plus"`
	Price       int    `json:"price" binding:"required,gt=0" example:"400"`
	UserID      string `json:"user_id" binding:"required,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" binding:"required" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

type UpdateSubscriptionRequest struct {
	ServiceName string `json:"service_name" binding:"required" example:"Yandex Plus"`
	Price       int    `json:"price" binding:"required,gt=0" example:"400"`
	UserID      string `json:"user_id" binding:"required,uuid" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" binding:"required" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

type SubscriptionResponse struct {
	ID          uuid.UUID `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	ServiceName string    `json:"service_name" example:"Yandex Plus"`
	Price       int       `json:"price" example:"400"`
	UserID      uuid.UUID `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string    `json:"start_date" example:"07-2025"`
	EndDate     *string   `json:"end_date,omitempty" example:"12-2025"`
	CreatedAt   time.Time `json:"created_at" example:"2025-01-15T10:30:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2025-01-15T10:30:00Z"`
}

type ListResponse struct {
	Data   []SubscriptionResponse `json:"data"`
	Total  int                    `json:"total" example:"100"`
	Limit  int                    `json:"limit" example:"10"`
	Offset int                    `json:"offset" example:"0"`
}

type TotalCostResponse struct {
	TotalCost int    `json:"total_cost" example:"1200"`
	StartDate string `json:"start_date" example:"01-2025"`
	EndDate   string `json:"end_date" example:"12-2025"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

func ParseMonthYear(dateStr string) (time.Time, error) {
	return time.Parse("01-2006", dateStr)
}

func FormatMonthYear(t time.Time) string {
	return t.Format("01-2006")
}
