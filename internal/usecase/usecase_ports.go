package usecase

import (
	"GoCurs_OrderMarket/internal/model"
	"context"
)

type OrderRepo interface {
	Create(ctx context.Context, order *model.Order) error
	UpdateStatus(ctx context.Context, id int64, status model.OrderStatus) error
	FindByID(ctx context.Context, id int64) (*model.Order, error)
}
