package service

import (
	"context"
	"fmt"
	"sync"

	"shared/common"
)

type store struct {
	mu     sync.RWMutex
	orders map[string]*common.Order
}

func NewStore() OrdersStore {
	return &store{
		orders: make(map[string]*common.Order),
	}
}

func (s *store) Create(ctx context.Context, order *common.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.orders[order.ID] = order
	return nil
}

func (s *store) GetByID(ctx context.Context, id string) (*common.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	order, exists := s.orders[id]
	if !exists {
		return nil, fmt.Errorf("order not found")
	}
	return order, nil
}
