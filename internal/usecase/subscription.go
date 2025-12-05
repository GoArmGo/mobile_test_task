package usecase

import (
	"context"
	"log/slog"
	"mobile_tt/internal/domain"
	"mobile_tt/internal/repository"

	"github.com/google/uuid"
)

type SubscriptionUseCase struct {
	repo   repository.SubscriptionRepository
	logger *slog.Logger
}

func NewSubscriptionUseCase(repo repository.SubscriptionRepository, logger *slog.Logger) *SubscriptionUseCase {
	return &SubscriptionUseCase{
		repo:   repo,
		logger: logger,
	}
}

func (uc *SubscriptionUseCase) Create(ctx context.Context, subscription *domain.Subscription) error {
	if err := subscription.Validate(); err != nil {
		uc.logger.Warn("subscription validation failed", "error", err)
		return err
	}

	return uc.repo.Create(ctx, subscription)
}

func (uc *SubscriptionUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *SubscriptionUseCase) List(ctx context.Context, filters domain.ListFilters) ([]domain.Subscription, int, error) {
	if filters.Limit <= 0 {
		filters.Limit = 10
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}

	return uc.repo.List(ctx, filters)
}

func (uc *SubscriptionUseCase) Update(ctx context.Context, subscription *domain.Subscription) error {
	if err := subscription.Validate(); err != nil {
		uc.logger.Warn("subscription validation failed", "error", err)
		return err
	}

	return uc.repo.Update(ctx, subscription)
}

func (uc *SubscriptionUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.repo.Delete(ctx, id)
}

func (uc *SubscriptionUseCase) CalculateTotalCost(ctx context.Context, filters domain.TotalCostFilters) (int, error) {
	if filters.StartDate.IsZero() || filters.EndDate.IsZero() {
		uc.logger.Warn("start_date and end_date are required for total cost calculation")
		return 0, domain.ErrInvalidDateRange
	}

	if filters.EndDate.Before(filters.StartDate) {
		uc.logger.Warn("end_date must be after start_date")
		return 0, domain.ErrInvalidDateRange
	}

	return uc.repo.CalculateTotalCost(ctx, filters)
}
