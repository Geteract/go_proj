package repository

import (
	"clean-http-server/internal/model"
	"context"
	"database/sql"
	"fmt"
)

type IOrderRepository interface {
	CreateOrder(ctx context.Context, userID int) (*model.Order, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]model.Order, error)
}

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) CreateOrder(ctx context.Context, userID int) (*model.Order, error) {
	query := `INSERT INTO orders (user_id, status, created_at, updated_at) 
              VALUES ($1, 'new', NOW(), NOW()) 
              RETURNING id, user_id, status, created_at, updated_at`

	var order model.Order
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&order.ID,
		&order.UserID,
		&order.Status,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return &order, nil
}

func (r *OrderRepository) GetOrdersByUserID(ctx context.Context, userID int) ([]model.Order, error) {
	query := `SELECT id, user_id, status, created_at, updated_at 
              FROM orders 
              WHERE user_id = $1 
              ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var order model.Order
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.Status,
			&order.CreatedAt,
			&order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, order)
	}

	return orders, nil
}
