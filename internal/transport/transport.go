package transport

import (
	"GoCurs_OrderMarket/internal/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderTransport struct {
	uc OrderUseCase
}

func NewOrderTransport(uc *usecase.OrderLogic) *OrderTransport {
	return &OrderTransport{uc: uc}
}

// CreateOrder godoc
// @Summary      Create order
// @Description  Creates a new order with status "new".
// @Tags         orders
// @Accept       json
// @Produce      json
// @Param        request body CreateOrderRequest true "Order creation data"
// @Success      201 {object} OrderResponse
// @Failure      400 {object} ErrorResponse "Invalid request body"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /orders/ [post]
func (h *OrderTransport) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	order, err := h.uc.CreateOrder(c.Request.Context(), req.TotalPrice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to create order"})
		return
	}

	c.JSON(http.StatusCreated, NewOrderResponse(order))
}

// PayOrder godoc
// @Summary      Pay order
// @Description  Changes order status to "paid".
// @Tags         orders
// @Produce      json
// @Param        id path int true "Order ID" example(1)
// @Success      200 {object} StatusResponse
// @Failure      400 {object} ErrorResponse "Invalid order ID or business error"
// @Router       /orders/{id}/pay [post]
func (h *OrderTransport) PayOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid order id"})
		return
	}

	if err := h.uc.PayOrder(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, StatusResponse{Status: "paid", OrderID: id})
}

// CancelOrder godoc
// @Summary      Cancel order
// @Description  Changes order status to "cancelled".
// @Tags         orders
// @Produce      json
// @Param        id path int true "Order ID" example(1)
// @Success      200 {object} StatusResponse
// @Failure      400 {object} ErrorResponse "Invalid order ID or business error"
// @Router       /orders/{id}/cancel [post]
func (h *OrderTransport) CancelOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid order id"})
		return
	}

	if err := h.uc.CancelOrder(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, StatusResponse{Status: "cancelled", OrderID: id})
}

// GetOrder godoc
// @Summary      Get order by ID
// @Description  Returns order data by identifier.
// @Tags         orders
// @Produce      json
// @Param        id path int true "Order ID" example(1)
// @Success      200 {object} OrderResponse
// @Failure      400 {object} ErrorResponse "Invalid order ID"
// @Failure      404 {object} ErrorResponse "Order not found"
// @Router       /orders/{id} [get]
func (h *OrderTransport) GetOrder(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid order id"})
		return
	}

	order, err := h.uc.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "order not found"})
		return
	}

	c.JSON(http.StatusOK, NewOrderResponse(order))
}
