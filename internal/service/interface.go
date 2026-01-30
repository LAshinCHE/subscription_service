package service

import (
	"context"
	"subscription_service/internal/models"

	"github.com/google/uuid"
)

type SubscriptionI interface {
	GetByID(ctx context.Context, id uuid.UUID) (models.Subscription, error)
	Create(ctx context.Context, sub models.Subscription) (uuid.UUID, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Update(ctx context.Context, sub models.UpdateSubscription) error

	List(
		ctx context.Context,
		userID *uuid.UUID,
		serviceName string,
		limit int,
		offset int,
	) ([]models.Subscription, int, error)

	GetTotal(
		ctx context.Context,
		startDate string,
		endDate string,
		userID *uuid.UUID,
		serviceName string,
	) (int, error)
}
