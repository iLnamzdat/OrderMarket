package repository

import (
	"GoCurs_OrderMarket/internal/model"
	"context"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

const ordersTable = "orders"

type OrderPostgres struct {
	db *sqlx.DB
}

func NewOrderPostgres(db *sqlx.DB) *OrderPostgres {
	return &OrderPostgres{db: db}
}

func (o *OrderPostgres) Create(ctx context.Context, order *model.Order) error {
	query := fmt.Sprintf(`
        INSERT INTO %s (status, total_price)
        VALUES ($1, $2)
        RETURNING id, created_at, updated_at
    `, ordersTable)

	err := o.db.QueryRowxContext(
		ctx,
		query,
		order.Status,
		order.TotalPrice,
	).Scan(
		&order.ID,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

func (o *OrderPostgres) UpdateStatus(ctx context.Context, id int64, status model.OrderStatus) error {
	query := fmt.Sprintf(`
        UPDATE %s
			SET status = $1, updated_at = NOW()
		WHERE id = $2
    `, ordersTable)

	_, err := o.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	return nil
}

func (o *OrderPostgres) FindByID(ctx context.Context, id int64) (*model.Order, error) {
	var order model.Order
	query := fmt.Sprintf(`
		SELECT id, status, total_price, created_at, updated_at 
		FROM %s WHERE id=$1`, ordersTable)

	err := o.db.GetContext(ctx, &order, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to find order: %w", err)
	}
	return &order, nil
}
