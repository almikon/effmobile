package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/almikon/effmobile/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, sub *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.CreatedAt,
		sub.UpdatedAt,
	)
	return err
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`
	var sub model.Subscription
	err := r.db.QueryRow(ctx, query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, sub *model.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $2, price = $3, start_date = $4, end_date = $5, updated_at = $6
		WHERE id = $1
	`
	result, err := r.db.Exec(ctx, query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.StartDate,
		sub.EndDate,
		sub.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *SubscriptionRepository) List(ctx context.Context, filter model.SubscriptionFilter) ([]model.Subscription, int, error) {
	var whereBuilder strings.Builder
	whereBuilder.WriteString("FROM subscriptions WHERE 1=1")

	args := []any{}
	argIndex := 1

	if filter.UserID != nil {
		whereBuilder.WriteString(" AND user_id = $")
		whereBuilder.WriteString(strconv.Itoa(argIndex))
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.ServiceName != "" {
		whereBuilder.WriteString(" AND service_name ILIKE $")
		whereBuilder.WriteString(strconv.Itoa(argIndex))
		args = append(args, "%"+filter.ServiceName+"%")
		argIndex++
	}

	baseQuery := whereBuilder.String()

	var countBuilder strings.Builder
	countBuilder.WriteString("SELECT COUNT(*) ")
	countBuilder.WriteString(baseQuery)

	var total int
	err := r.db.QueryRow(ctx, countBuilder.String(), args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	var dataBuilder strings.Builder
	dataBuilder.WriteString("SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at ")
	dataBuilder.WriteString(baseQuery)
	dataBuilder.WriteString(" ORDER BY created_at DESC")

	if filter.Limit > 0 {
		dataBuilder.WriteString(" LIMIT $")
		dataBuilder.WriteString(strconv.Itoa(argIndex))
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		dataBuilder.WriteString(" OFFSET $")
		dataBuilder.WriteString(strconv.Itoa(argIndex))
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, dataBuilder.String(), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var subscriptions []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, total, nil
}

func (r *SubscriptionRepository) GetTotalCost(ctx context.Context, startDate, endDate time.Time, userID *uuid.UUID, serviceName string) (int, error) {
	var queryBuilder strings.Builder
	queryBuilder.WriteString(`
		SELECT COALESCE(SUM(
			price * (
				(DATE_PART('year', LEAST(COALESCE(end_date, $2), $2)) - DATE_PART('year', GREATEST(start_date, $1))) * 12 +
				(DATE_PART('month', LEAST(COALESCE(end_date, $2), $2)) - DATE_PART('month', GREATEST(start_date, $1))) + 1
			)
		), 0)
		FROM subscriptions
		WHERE start_date <= $2 AND (end_date IS NULL OR end_date >= $1)
	`)

	args := []any{startDate, endDate}
	argIndex := 3

	if userID != nil {
		queryBuilder.WriteString(" AND user_id = $")
		queryBuilder.WriteString(strconv.Itoa(argIndex))
		args = append(args, *userID)
		argIndex++
	}

	if serviceName != "" {
		queryBuilder.WriteString(" AND service_name ILIKE $")
		queryBuilder.WriteString(strconv.Itoa(argIndex))
		args = append(args, "%"+serviceName+"%")
	}

	var totalCost int
	err := r.db.QueryRow(ctx, queryBuilder.String(), args...).Scan(&totalCost)
	if err != nil {
		return 0, err
	}

	return totalCost, nil
}
