package service

import (
	"clean-http-server/internal/model"
	"clean-http-server/internal/repository"
	"context"
	"fmt"
)

type IOrderService interface {
	CreateOrder(ctx context.Context, userID int) (*model.Order, error)
	GetUserOrders(ctx context.Context, userID int) ([]model.Order, error)
}

type OrderService struct {
	orderRepo repository.IOrderRepository
}

func NewOrderService(orderRepo repository.IOrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, userID int) (*model.Order, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	order, err := s.orderRepo.CreateOrder(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return order, nil
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID int) ([]model.Order, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	orders, err := s.orderRepo.GetOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}

	return orders, nil
}
