package storage

import (
	"context"
	"subscription_service/internal/models"
	"time"

	"github.com/google/uuid"
)

type Subscription interface {
	Create(ctx context.Context, sub models.Subscription) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (models.Subscription, error)
	Update(ctx context.Context, sub models.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(
		ctx context.Context,
		userID *uuid.UUID,
		serviceName string,
		limit int,
		offset int,
	) ([]models.Subscription, int, error)
	GetForPeriod(
		ctx context.Context,
		start time.Time,
		end time.Time,
		userID *uuid.UUID,
		serviceName string,
	) ([]models.Subscription, error)
}
