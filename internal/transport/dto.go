package transport

import "GoCurs_OrderMarket/internal/model"

// CreateOrderRequest represents request body for order creation.
type CreateOrderRequest struct {
	// Total order amount. Must be greater than 0.
	// example: 1499.90
	TotalPrice float64 `json:"total_price" binding:"required,gt=0" example:"1499.90"`
}

// OrderResponse represents order data returned by API.
type OrderResponse struct {
	// Order identifier.
	// example: 1
	ID int64 `json:"id" example:"1"`

	// Current order status.
	// example: new
	Status string `json:"status" example:"new" enums:"new,paid,cancelled"`

	// Total order amount.
	// example: 1499.90
	TotalPrice float64 `json:"total_price" example:"1499.90"`

	// Order creation date and time.
	// example: 2026-05-17T12:00:00Z
	CreatedAt string `json:"created_at" example:"2026-05-17T12:00:00Z"`

	// Order last update date and time.
	// example: 2026-05-17T12:10:00Z
	UpdatedAt string `json:"updated_at" example:"2026-05-17T12:10:00Z"`
}

func NewOrderResponse(order *model.Order) OrderResponse {
	return OrderResponse{
		ID:         order.ID,
		Status:     string(order.Status),
		TotalPrice: order.TotalPrice,
		CreatedAt:  order.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:  order.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

// StatusResponse represents result of order status change.
type StatusResponse struct {
	// New order status.
	// example: paid
	Status string `json:"status" example:"paid"`

	// Order identifier.
	// example: 1
	OrderID int64 `json:"order_id,omitempty" example:"1"`
}

// ErrorResponse represents API error response.
type ErrorResponse struct {
	// Error message.
	// example: invalid order id
	Error string `json:"error" example:"invalid order id"`
}

// HealthResponse represents service health status.
type HealthResponse struct {
	// Service status.
	// example: ok
	Status string `json:"status" example:"ok"`
}
