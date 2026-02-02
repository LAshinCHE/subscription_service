package service

import (
	"context"
	"errors"
	"strings"
	"subscription_service/internal/models"
	"subscription_service/internal/storage"
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	repo storage.Subscription
}

func NewSubscription(repo storage.Subscription) *Subscription {
	return &Subscription{
		repo: repo,
	}
}

func (s *Subscription) Update(
	ctx context.Context,
	usub models.UpdateSubscription,
) error {

	sub, err := s.repo.GetByID(ctx, usub.ID)
	if err != nil {
		return err
	}

	if usub.ServiceName != nil {
		if strings.TrimSpace(*usub.ServiceName) == "" {
			return errors.New("service_name cannot be empty")
		}
		sub.ServiceName = *usub.ServiceName
	}

	if usub.Price != nil {
		if *usub.Price <= 0 {
			return errors.New("price must be positive")
		}
		sub.Price = *usub.Price
	}

	if usub.StartDate != nil {
		t, err := time.Parse("01-2006", *usub.StartDate)
		if err != nil {
			return errors.New("invalid start_date format")
		}
		sub.StartDate = t
	}

	if usub.EndDate != nil {
		t, err := time.Parse("01-2006", *usub.EndDate)
		if err != nil {
			return errors.New("invalid end_date format")
		}
		sub.EndDate = &t
	}

	return s.repo.Update(ctx, sub)
}

func (s *Subscription) GetByID(ctx context.Context, id uuid.UUID) (models.Subscription, error) {
	return models.Subscription{}, nil
}
func (s *Subscription) Create(ctx context.Context, sub models.Subscription) (uuid.UUID, error) {
	return uuid.New(), nil
}
func (s *Subscription) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (s *Subscription) List(
	ctx context.Context,
	userID *uuid.UUID,
	serviceName string,
	limit int,
	offset int,
) ([]models.Subscription, int, error) {
	return nil, 0, nil
}

func (s *Subscription) GetTotal(
	ctx context.Context,
	startDate string,
	endDate string,
	userID *uuid.UUID,
	serviceName string,
) (int, error) {
	return 0, nil
}
