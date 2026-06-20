package usecase

import (
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/order"
	"quick_bite/domains/orderitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
)

type CreateOrderCartRepository interface {
	GetByUserID(userID uuid.UUID) (*cart.Cart, error)
	Delete(cart cart.Cart) error
}

type CreateOrderCartItemRepository interface {
	List(cartID uuid.UUID) ([]*cartitem.CartItem, error)
	DeleteMany(items []*cartitem.CartItem) error
}

type CreateOrderStoreRepository interface {
	Get(id uuid.UUID) (*store.Store, error)
}

type CreateOrderMenuItemRepository interface {
	Get(id uuid.UUID) (*menuitem.MenuItem, error)
}

type CreateOrderOrderRepository interface {
	Create(order order.Order) error
}

type CreateOrderOrderItemRepository interface {
	CreateMany(items []*orderitem.OrderItem) error
}

type CreateOrderTxRepositories struct {
	OrderRepo     CreateOrderOrderRepository
	MenuItemRepo  CreateOrderMenuItemRepository
	OrderItemRepo CreateOrderOrderItemRepository
	CartItemRepo  CreateOrderCartItemRepository
	CartRepo      CreateOrderCartRepository
}

type CreateOrderTxManager interface {
	Transaction(fn func(repos *CreateOrderTxRepositories) error) error
}
