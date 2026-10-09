package main

import (
	"errors"
	"sync"

	"github.com/Makda-Yoseph/addis_eats_backend.git/internal/menu"
	"github.com/Makda-Yoseph/addis_eats_backend.git/internal/order"
)

var ErrDishNotFound = errors.New("Dish not found!")

type memoryStore struct{
	Dishes []menu.Dish
}

func NewMemoryStore() *memoryStore {
	return &memoryStore{
		Dishes: []menu.Dish{
			{ID: "d1", Name: "Shiro Wot", PriceSantim: 12000, IsFasting: true},
			{ID: "d2", Name: "Beef Tibs", PriceSantim: 25000, IsFasting: false},
			{ID: "d3", Name: "Beyaynetu", PriceSantim: 18000, IsFasting: true},
			{ID: "d4", Name: "Special Kitfo", PriceSantim: 32000, IsFasting: false},
			{ID: "d5", Name: "Doro Wot", PriceSantim: 35000, IsFasting: false},
			{ID: "d6", Name: "Asa Tibs", PriceSantim: 22000, IsFasting: true},
			{ID: "d7", Name: "Firfir", PriceSantim: 15000, IsFasting: true},
			{ID: "d8", Name: "Gomen besiga", PriceSantim: 20000, IsFasting: false},
		},
	}
}
// func (s *memoryStore)DeleteDish(id string)error{
	
// }
func (s *memoryStore)AddDish(dish menu.Dish){
	s.Dishes = append(s.Dishes, dish )
}

func(s *memoryStore) AllDishes()([]menu.Dish, error){
	if len(s.Dishes) == 0 {
		return nil, errors.New("no dishes found in store")
	}
	return s.Dishes, nil
}

func(s *memoryStore)GetbyId(id string)(menu.Dish, error){
	for _,item := range s.Dishes{
		if item.ID == id{
			return item,nil
		}

	}
	return menu.Dish{}, ErrDishNotFound
}


type OrderStore struct{
	mu sync.RWMutex
	orders []order.Order
	nextID int
}
func NewOrderStore() *OrderStore {
	return &OrderStore{
		orders: []order.Order{
			{
				ID:     "ord-101",
				Area:   "Bole",
				IsPaid: true,
				Items: []menu.Dish{
					{ID: "d1", Name: "Shiro Wot", PriceSantim: 12000, IsFasting: true},
					{ID: "d3", Name: "Beyaynetu", PriceSantim: 18000, IsFasting: true},
				},
			},
			{
				ID:     "ord-102",
				Area:   "Kazanchis",
				IsPaid: false,
				Items: []menu.Dish{
					{ID: "d4", Name: "Special Kitfo", PriceSantim: 32000, IsFasting: false},
					{ID: "d2", Name: "Beef Tibs", PriceSantim: 25000, IsFasting: false},
				},
			},
			{
				ID:     "ord-103",
				Area:   "Piassa",
				IsPaid: true,
				Items: []menu.Dish{
					{ID: "d5", Name: "Doro Wot", PriceSantim: 35000, IsFasting: false},
					{ID: "d7", Name: "Firfir", PriceSantim: 15000, IsFasting: true},
				},
			},
		},
		nextID: 4, 
	}
}

func (s *OrderStore) Save(order order.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.orders = append(s.orders, order)
	return nil
}
func (s *OrderStore) FindByID(id string) (order.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()	
	for _, order := range s.orders {
		if order.ID == id {
			return order, nil
		}
	}
	return order.Order{}, errors.New("order not found")
}
func (s *OrderStore) delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, order := range s.orders {
		if order.ID == id {
			s.orders = append(s.orders[:i], s.orders[i+1:]...)
			return nil
		}
	}
	return errors.New("order not found")
}
func (s *OrderStore) all() ([]order.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.orders,nil
}
