package usecase

import (
	"GoCurs_OrderMarket/internal/model"
	"context"
	"fmt"
	"time"
)

type OrderLogic struct {
	repo OrderRepo
}

func NewOrderLogic(repo OrderRepo) *OrderLogic {
	return &OrderLogic{repo: repo}
}

func (l *OrderLogic) CreateOrder(ctx context.Context, totalPrice float64) (*model.Order, error) {
	order := &model.Order{
		Status:     model.OrderStatusNew,
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := l.repo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	return order, nil
}

func (l *OrderLogic) PayOrder(ctx context.Context, orderID int64) error {
	order, err := l.repo.FindByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("order not found: %w", err)
	}

	return l.repo.UpdateStatus(ctx, order.ID, model.OrderStatusPaid)
}

func (l *OrderLogic) CancelOrder(ctx context.Context, orderID int64) error {
	order, err := l.repo.FindByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("order not found: %w", err)
	}

	return l.repo.UpdateStatus(ctx, order.ID, model.OrderStatusCancelled)
}

func (l *OrderLogic) GetOrder(ctx context.Context, orderID int64) (*model.Order, error) {
	return l.repo.FindByID(ctx, orderID)
}
