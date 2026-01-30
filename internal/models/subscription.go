package models

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionInput struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserID      string `json:"user_id"`
	StartDate   string `json:"start_date"` // "07-2025"
}

type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
}

func (in SubscriptionInput) ToDomain() (Subscription, error) {
	t, err := time.Parse("01-2006", in.StartDate)
	if err != nil {
		return Subscription{}, err
	}
	return Subscription{
		ServiceName: in.ServiceName,
		Price:       in.Price,
		UserID:      uuid.MustParse(in.UserID),
		StartDate:   t,
		EndDate:     nil,
	}, nil
}

type UpdateSubscription struct {
	ID          uuid.UUID
	ServiceName *string
	Price       *int
	StartDate   *string
	EndDate     *string
}
