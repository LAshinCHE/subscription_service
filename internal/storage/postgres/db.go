package repository

import (
	"context"
	"fmt"
	"strings"
	"subscription_service/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepo struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(
	ctx context.Context,
	sub models.Subscription,
) (uuid.UUID, error) {

	query := `
		INSERT INTO subscriptions (
			id, service_name, price, user_id, start_date, end_date
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	var id uuid.UUID
	err := r.db.QueryRow(
		ctx,
		query,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&id)

	return id, err
}

func (r *SubscriptionRepo) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (models.Subscription, error) {

	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`

	var sub models.Subscription

	err := r.db.QueryRow(ctx, query, id).
		Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		)

	return sub, err
}

func (r *SubscriptionRepo) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {

	_, err := r.db.Exec(
		ctx,
		`DELETE FROM subscriptions WHERE id = $1`,
		id,
	)

	return err
}

func (r *SubscriptionRepo) Update(
	ctx context.Context,
	sub models.Subscription,
) error {

	set := make([]string, 0)
	args := make([]any, 0)
	argID := 1

	if sub.ServiceName != "" {
		set = append(set, fmt.Sprintf("service_name = $%d", argID))
		args = append(args, sub.ServiceName)
		argID++
	}

	if sub.Price != 0 {
		set = append(set, fmt.Sprintf("price = $%d", argID))
		args = append(args, sub.Price)
		argID++
	}

	set = append(set, fmt.Sprintf("start_date = $%d", argID))
	args = append(args, sub.StartDate)
	argID++

	if sub.EndDate != nil {
		set = append(set, fmt.Sprintf("end_date = $%d", argID))
		args = append(args, sub.EndDate)
		argID++
	}

	if len(set) == 0 {
		return nil
	}

	query := fmt.Sprintf(
		"UPDATE subscriptions SET %s, updated_at = now() WHERE id = $%d",
		strings.Join(set, ", "),
		argID,
	)

	args = append(args, sub.ID)

	_, err := r.db.Exec(ctx, query, args...)
	return err
}

func (r *SubscriptionRepo) List(
	ctx context.Context,
	userID *uuid.UUID,
	serviceName string,
	limit int,
	offset int,
) ([]models.Subscription, int, error) {

	where := []string{"1=1"}
	args := []any{}
	argID := 1

	if userID != nil {
		where = append(where, fmt.Sprintf("user_id = $%d", argID))
		args = append(args, *userID)
		argID++
	}

	if serviceName != "" {
		where = append(where, fmt.Sprintf("service_name = $%d", argID))
		args = append(args, serviceName)
		argID++
	}

	whereSQL := strings.Join(where, " AND ")

	countQuery := fmt.Sprintf(
		"SELECT COUNT(*) FROM subscriptions WHERE %s",
		whereSQL,
	)

	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, argID, argID+1)

	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var subs []models.Subscription

	for rows.Next() {
		var sub models.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		); err != nil {
			return nil, 0, err
		}
		subs = append(subs, sub)
	}

	return subs, total, nil
}

func (r *SubscriptionRepo) GetForPeriod(
	ctx context.Context,
	start time.Time,
	end time.Time,
	userID *uuid.UUID,
	serviceName string,
) ([]models.Subscription, error) {

	where := []string{
		"start_date <= $1",
		"(end_date IS NULL OR end_date >= $2)",
	}

	args := []any{end, start}
	argID := 3

	if userID != nil {
		where = append(where, fmt.Sprintf("user_id = $%d", argID))
		args = append(args, *userID)
		argID++
	}

	if serviceName != "" {
		where = append(where, fmt.Sprintf("service_name = $%d", argID))
		args = append(args, serviceName)
	}

	query := fmt.Sprintf(`
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription

	for rows.Next() {
		var sub models.Subscription
		if err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}

	return subs, nil
}
