package service

import (
	"log"

	"github.com/lastlife77/go-order/internal/domain"
)

type OrderRepository interface {
	Create(order domain.Order) (string, error)
	Get(id string) (domain.Order, error)
	GetForCache() ([]domain.Order, error)
}

type Cache interface {
	Get(key string) (domain.Order, bool)
	Set(key string, value domain.Order)
	Init(items []domain.Order)
}

type OrderService struct {
	repo  OrderRepository
	cache Cache
}

func NewOrderService(r OrderRepository, c Cache) *OrderService {
	return &OrderService{
		repo:  r,
		cache: c,
	}
}

func (s *OrderService) Create(order domain.Order) (string, error) {

	return s.repo.Create(order)
}

func (s *OrderService) Get(id string) (domain.Order, error) {
	order, isCached := s.cache.Get(id)
	if isCached {
		return order, nil
	}

	order, err := s.repo.Get(id)
	if err != nil {
		return order, nil
	}

	s.cache.Set(id, order)

	return order, nil
}

func (s *OrderService) InitCache() {
	orders, err := s.repo.GetForCache()
	if err != nil {
		log.Println(err)
	}
	s.cache.Init(orders)
}
