package service

import (
	"context"
	"errors"
	"time"

	"github.com/almikon/effmobile/internal/model"
	"github.com/almikon/effmobile/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrInvalidDateFormat    = errors.New("invalid date format, expected MM-YYYY")
	ErrInvalidUUID          = errors.New("invalid UUID format")
)

type SubscriptionService struct {
	repo   *repository.SubscriptionRepository
	logger *zap.Logger
}

func NewSubscriptionService(repo *repository.SubscriptionRepository, logger *zap.Logger) *SubscriptionService {
	return &SubscriptionService{
		repo:   repo,
		logger: logger,
	}
}

func (s *SubscriptionService) Create(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	s.logger.Info("creating subscription",
		zap.String("service_name", req.ServiceName),
		zap.String("user_id", req.UserID),
	)

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		s.logger.Error("invalid user_id format", zap.Error(err))
		return nil, ErrInvalidUUID
	}

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		s.logger.Error("invalid start_date format", zap.Error(err))
		return nil, ErrInvalidDateFormat
	}

	var endDate *time.Time
	if req.EndDate != "" {
		ed, err := parseMonthYear(req.EndDate)
		if err != nil {
			s.logger.Error("invalid end_date format", zap.Error(err))
			return nil, ErrInvalidDateFormat
		}
		endDate = &ed
	}

	now := time.Now()
	sub := &model.Subscription{
		ID:          uuid.New(),
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		s.logger.Error("failed to create subscription", zap.Error(err))
		return nil, err
	}

	s.logger.Info("subscription created successfully", zap.String("id", sub.ID.String()))
	return sub, nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	s.logger.Info("getting subscription", zap.String("id", id))

	uid, err := uuid.Parse(id)
	if err != nil {
		s.logger.Error("invalid id format", zap.Error(err))
		return nil, ErrInvalidUUID
	}

	sub, err := s.repo.GetByID(ctx, uid)
	if err != nil {
		s.logger.Error("failed to get subscription", zap.Error(err))
		return nil, err
	}

	if sub == nil {
		s.logger.Warn("subscription not found", zap.String("id", id))
		return nil, ErrSubscriptionNotFound
	}

	return sub, nil
}

func (s *SubscriptionService) Update(ctx context.Context, id string, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	s.logger.Info("updating subscription", zap.String("id", id))

	sub, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.ServiceName != "" {
		sub.ServiceName = req.ServiceName
	}

	if req.Price > 0 {
		sub.Price = req.Price
	}

	if req.StartDate != "" {
		startDate, err := parseMonthYear(req.StartDate)
		if err != nil {
			s.logger.Error("invalid start_date format", zap.Error(err))
			return nil, ErrInvalidDateFormat
		}
		sub.StartDate = startDate
	}

	if req.EndDate != "" {
		endDate, err := parseMonthYear(req.EndDate)
		if err != nil {
			s.logger.Error("invalid end_date format", zap.Error(err))
			return nil, ErrInvalidDateFormat
		}
		sub.EndDate = &endDate
	}

	sub.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, sub); err != nil {
		s.logger.Error("failed to update subscription", zap.Error(err))
		return nil, err
	}

	s.logger.Info("subscription updated successfully", zap.String("id", id))
	return sub, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	s.logger.Info("deleting subscription", zap.String("id", id))

	uid, err := uuid.Parse(id)
	if err != nil {
		s.logger.Error("invalid id format", zap.Error(err))
		return ErrInvalidUUID
	}

	if err := s.repo.Delete(ctx, uid); err != nil {
		s.logger.Error("failed to delete subscription", zap.Error(err))
		return ErrSubscriptionNotFound
	}

	s.logger.Info("subscription deleted successfully", zap.String("id", id))
	return nil
}

func (s *SubscriptionService) List(ctx context.Context, filter model.SubscriptionFilter) ([]model.Subscription, int, error) {
	s.logger.Info("listing subscriptions",
		zap.Int("limit", filter.Limit),
		zap.Int("offset", filter.Offset),
	)

	subs, total, err := s.repo.List(ctx, filter)
	if err != nil {
		s.logger.Error("failed to list subscriptions", zap.Error(err))
		return nil, 0, err
	}

	s.logger.Info("subscriptions listed", zap.Int("count", len(subs)), zap.Int("total", total))
	return subs, total, nil
}

func (s *SubscriptionService) GetTotalCost(ctx context.Context, req *model.TotalCostRequest) (*model.TotalCostResponse, error) {
	s.logger.Info("calculating total cost",
		zap.String("start_date", req.StartDate),
		zap.String("end_date", req.EndDate),
		zap.String("user_id", req.UserID),
		zap.String("service_name", req.ServiceName),
	)

	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		s.logger.Error("invalid start_date format", zap.Error(err))
		return nil, ErrInvalidDateFormat
	}

	endDate, err := parseMonthYear(req.EndDate)
	if err != nil {
		s.logger.Error("invalid end_date format", zap.Error(err))
		return nil, ErrInvalidDateFormat
	}

	var userID *uuid.UUID
	if req.UserID != "" {
		uid, err := uuid.Parse(req.UserID)
		if err != nil {
			s.logger.Error("invalid user_id format", zap.Error(err))
			return nil, ErrInvalidUUID
		}
		userID = &uid
	}

	totalCost, err := s.repo.GetTotalCost(ctx, startDate, endDate, userID, req.ServiceName)
	if err != nil {
		s.logger.Error("failed to calculate total cost", zap.Error(err))
		return nil, err
	}

	resp := &model.TotalCostResponse{
		TotalCost:   totalCost,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
	}

	s.logger.Info("total cost calculated", zap.Int("total_cost", totalCost))
	return resp, nil
}

func parseMonthYear(dateStr string) (time.Time, error) {
	return time.Parse("01-2006", dateStr)
}
