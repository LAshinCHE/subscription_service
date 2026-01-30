package service

import (
	"context"
	"errors"
	"strings"
	"subscription_service/internal/models"
	"subscription_service/internal/storage"
	"time"
)

type Subscription struct {
	repo storage.Subscription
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
