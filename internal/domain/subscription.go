package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidDateRange = errors.New("invalid date range")
)

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (s *Subscription) Validate() error {
	if s.ServiceName == "" {
		return errors.New("service_name is required")
	}
	if s.Price <= 0 {
		return errors.New("price must be positive")
	}
	if s.UserID == uuid.Nil {
		return errors.New("user_id is required")
	}
	if s.StartDate.IsZero() {
		return errors.New("start_date is required")
	}
	if s.EndDate != nil && s.EndDate.Before(s.StartDate) {
		return errors.New("end_date must be after start_date")
	}
	return nil
}

type ListFilters struct {
	UserID      *uuid.UUID
	ServiceName *string
	Limit       int
	Offset      int
}

type TotalCostFilters struct {
	UserID      *uuid.UUID
	ServiceName *string
	StartDate   time.Time
	EndDate     time.Time
}
