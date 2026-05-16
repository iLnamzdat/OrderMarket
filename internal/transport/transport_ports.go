package transport

import (
	"GoCurs_OrderMarket/internal/model"
	"context"
)

type OrderUseCase interface {
	CreateOrder(ctx context.Context, totalPrice float64) (*model.Order, error)
	PayOrder(ctx context.Context, orderID int64) error
	CancelOrder(ctx context.Context, orderID int64) error
	GetOrder(ctx context.Context, orderID int64) (*model.Order, error)
}
