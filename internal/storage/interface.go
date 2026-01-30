package storage

import (
	"context"
	"subscription_service/internal/models"

	"github.com/google/uuid"
)

type Subscription interface {
	Update(ctx context.Context, sub models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (models.Subscription, error)
}
