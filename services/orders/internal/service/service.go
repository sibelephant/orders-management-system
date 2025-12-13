package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"shared/common"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order *common.Order) (*common.Order, error)
	GetOrder(ctx context.Context, id string) (*common.Order, error)
}

type OrdersStore interface {
	Create(ctx context.Context, order *common.Order) error
	GetByID(ctx context.Context, id string) (*common.Order, error)
}

type service struct {
	store OrdersStore
}

func NewService(store OrdersStore) OrderService {
	return &service{store: store}
}

func (s *service) CreateOrder(ctx context.Context, order *common.Order) (*common.Order, error) {
	order.ID = uuid.New().String()
	order.CreatedAt = time.Now()
	order.Status = "pending"
	
	// Calculate total
	var total float64
	for _, item := range order.Items {
		total += item.Price * float64(item.Quantity)
	}
	order.Total = total
	
	if err := s.store.Create(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *service) GetOrder(ctx context.Context, id string) (*common.Order, error) {
	return s.store.GetByID(ctx, id)
}
