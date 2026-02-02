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

func (s *Subscription) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (models.Subscription, error) {

	return s.repo.GetByID(ctx, id)
}

func (s *Subscription) Create(
	ctx context.Context,
	sub models.Subscription,
) (uuid.UUID, error) {

	if sub.Price <= 0 {
		return uuid.Nil, errors.New("price must be greater than zero")
	}

	return s.repo.Create(ctx, sub)
}

func (s *Subscription) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {

	return s.repo.Delete(ctx, id)
}

func (s *Subscription) List(
	ctx context.Context,
	userID *uuid.UUID,
	serviceName string,
	limit int,
	offset int,
) ([]models.Subscription, int, error) {

	if limit <= 0 {
		limit = 10
	}

	if offset < 0 {
		offset = 0
	}

	return s.repo.List(ctx, userID, serviceName, limit, offset)
}

func (s *Subscription) GetTotal(
	ctx context.Context,
	startDate string,
	endDate string,
	userID *uuid.UUID,
	serviceName string,
) (int, error) {

	start, err := time.Parse("01-2006", startDate)
	if err != nil {
		return 0, errors.New("invalid start_date format")
	}

	end, err := time.Parse("01-2006", endDate)
	if err != nil {
		return 0, errors.New("invalid end_date format")
	}

	if end.Before(start) {
		return 0, errors.New("end_date must be after start_date")
	}

	subs, err := s.repo.GetForPeriod(ctx, start, end, userID, serviceName)
	if err != nil {
		return 0, err
	}

	total := 0

	for _, sub := range subs {
		total += sub.Price * countMonths(sub, start, end)
	}

	return total, nil
}

func countMonths(
	sub models.Subscription,
	periodStart time.Time,
	periodEnd time.Time,
) int {

	start := maxDate(sub.StartDate, periodStart)
	end := periodEnd

	if sub.EndDate != nil && sub.EndDate.Before(end) {
		end = *sub.EndDate
	}

	if end.Before(start) {
		return 0
	}

	years := end.Year() - start.Year()
	months := int(end.Month() - start.Month())

	return years*12 + months + 1
}

func maxDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
