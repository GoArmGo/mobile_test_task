package repository

import (
	"context"
	"mobile_tt/internal/domain"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	List(ctx context.Context, filters domain.ListFilters) ([]domain.Subscription, int, error)
	Update(ctx context.Context, subscription *domain.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	CalculateTotalCost(ctx context.Context, filters domain.TotalCostFilters) (int, error)
}
