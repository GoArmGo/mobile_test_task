package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"mobile_tt/internal/domain"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type subscriptionRepository struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewSubscriptionRepository(db *sql.DB, logger *slog.Logger) *subscriptionRepository {
	return &subscriptionRepository{
		db:     db,
		logger: logger,
	}
}

func (r *subscriptionRepository) Create(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	subscription.ID = uuid.New()
	subscription.CreatedAt = time.Now()
	subscription.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx, query,
		subscription.ID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	)

	if err != nil {
		r.logger.Error("failed to create subscription", "error", err)
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	r.logger.Info("subscription created successfully",
		"subscription_id", subscription.ID,
		"user_id", subscription.UserID,
		"service_name", subscription.ServiceName)

	return nil
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	subscription := &domain.Subscription{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Warn("subscription not found", "subscription_id", id)
			return nil, fmt.Errorf("subscription not found")
		}
		r.logger.Error("failed to get subscription", "error", err)
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return subscription, nil
}

func (r *subscriptionRepository) List(ctx context.Context, filters domain.ListFilters) ([]domain.Subscription, int, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE 1=1
	`
	countQuery := `SELECT COUNT(*) FROM subscriptions WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if filters.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		countQuery += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filters.UserID)
		argIndex++
	}

	if filters.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIndex)
		countQuery += fmt.Sprintf(" AND service_name ILIKE $%d", argIndex)
		args = append(args, "%"+*filters.ServiceName+"%")
		argIndex++
	}

	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		r.logger.Error("failed to count subscriptions", "error", err)
		return nil, 0, fmt.Errorf("failed to count subscriptions: %w", err)
	}

	query += " ORDER BY created_at DESC"
	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
		argIndex++
	}
	if filters.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filters.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.Error("failed to list subscriptions", "error", err)
		return nil, 0, fmt.Errorf("failed to list subscriptions: %w", err)
	}
	defer rows.Close()

	subscriptions := []domain.Subscription{}
	for rows.Next() {
		var s domain.Subscription
		err := rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("failed to scan subscription", "error", err)
			return nil, 0, fmt.Errorf("failed to scan subscription: %w", err)
		}
		subscriptions = append(subscriptions, s)
	}

	r.logger.Info("subscriptions listed successfully", "count", len(subscriptions), "total", total)

	return subscriptions, total, nil
}

func (r *subscriptionRepository) Update(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5, updated_at = $6
		WHERE id = $7
	`

	subscription.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		subscription.UpdatedAt,
		subscription.ID,
	)

	if err != nil {
		r.logger.Error("failed to update subscription", "error", err)
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		r.logger.Warn("subscription not found for update", "subscription_id", subscription.ID)
		return fmt.Errorf("subscription not found")
	}

	r.logger.Info("subscription updated successfully", "subscription_id", subscription.ID)

	return nil
}

func (r *subscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Error("failed to delete subscription", "error", err)
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		r.logger.Warn("subscription not found for deletion", "subscription_id", id)
		return fmt.Errorf("subscription not found")
	}

	r.logger.Info("subscription deleted successfully", "subscription_id", id)

	return nil
}

func (r *subscriptionRepository) CalculateTotalCost(ctx context.Context, filters domain.TotalCostFilters) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0) as total
		FROM subscriptions
		WHERE 
			start_date <= $1 AND 
			(end_date IS NULL OR end_date >= $2)
	`
	args := []interface{}{filters.EndDate, filters.StartDate}
	argIndex := 3

	if filters.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filters.UserID)
		argIndex++
	}

	if filters.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIndex)
		args = append(args, "%"+*filters.ServiceName+"%")
	}

	var total int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&total)
	if err != nil {
		r.logger.Error("failed to calculate total cost", "error", err)
		return 0, fmt.Errorf("failed to calculate total cost: %w", err)
	}

	r.logger.Info("total cost calculated successfully",
		"total", total,
		"start_date", filters.StartDate,
		"end_date", filters.EndDate)

	return total, nil
}
