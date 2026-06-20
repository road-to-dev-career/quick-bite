package usecase

import (
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/order"
	"quick_bite/domains/orderitem"

	"gorm.io/gorm"
)

type GormCreateOrderTxManager struct {
	db *gorm.DB
}

func NewGormCreateOrderTxManager(db *gorm.DB) *GormCreateOrderTxManager {
	return &GormCreateOrderTxManager{db: db}
}

func (m *GormCreateOrderTxManager) Transaction(fn func(repos *CreateOrderTxRepositories) error) error {
	return m.db.Transaction(func(tx *gorm.DB) error {
		repos := &CreateOrderTxRepositories{
			OrderRepo:     order.NewOrderRepogitory(tx),
			MenuItemRepo:  menuitem.NewMenuItemRepogitory(tx),
			OrderItemRepo: orderitem.NewOrderItemRepogitory(tx),
			CartItemRepo:  cartitem.NewCartItemRepogitory(tx),
			CartRepo:      cart.NewCartRepogitory(tx),
		}

		return fn(repos)
	})
}
