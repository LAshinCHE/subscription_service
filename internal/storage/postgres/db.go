package postgres

import (
	"context"
	"subscription_service/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(driver *pgxpool.Pool) *Repository {
	return &Repository{
		driver,
	}
}

func (r *Repository) Update(ctx context.Context, sub models.Subscription) error {
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (models.Subscription, error) {
	return models.Subscription{}, nil
}
