package order

import (
	"quick_bite/domains/orderitem"
	"quick_bite/domains/store"
	"quick_bite/domains/users"
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusAccepted   OrderStatus = "accepted"
	OrderStatusPreparing  OrderStatus = "preparing"
	OrderStatusReady      OrderStatus = "ready"
	OrderStatusDelivering OrderStatus = "delivering"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCanceled   OrderStatus = "canceled"
)

type Order struct {
	ID              uuid.UUID              `json:"id" gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	UserID          uuid.UUID              `json:"user_id" gorm:"column:user_id;type:char(36);not null"`
	User            *users.User            `json:"user,omitempty" gorm:"-"`
	StoreID         uuid.UUID              `json:"store_id" gorm:"column:store_id;type:char(36);not null"`
	Store           *store.Store           `json:"store,omitempty" gorm:"-"`
	Status          OrderStatus            `json:"status" gorm:"column:status;not null"`
	Subtotal        int                    `json:"subtotal" gorm:"column:subtotal;not null;check:subtotal >= 0"`
	DeliveryFee     int                    `json:"delivery_fee" gorm:"column:delivery_fee;not null;check:delivery_fee >= 0"`
	TotalAmount     int                    `json:"total_amount" gorm:"column:total_amount;not null;check:total_amount >= 0"`
	DeliveryAddress string                 `json:"delivery_address" gorm:"column:delivery_address;type:text;not null"`
	OrderItems      []*orderitem.OrderItem `json:"order_items,omitempty" gorm:"-"`
	OrderedAt       time.Time              `json:"ordered_at" gorm:"column:ordered_at;not null"`
	AcceptedAt      *time.Time             `json:"accepted_at,omitempty" gorm:"column:accepted_at"`
	PreparingAt     *time.Time             `json:"preparing_at,omitempty" gorm:"column:preparing_at"`
	ReadyAt         *time.Time             `json:"ready_at,omitempty" gorm:"column:ready_at"`
	CanceledAt      *time.Time             `json:"canceled_at,omitempty" gorm:"column:canceled_at"`
	CreatedAt       time.Time              `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time              `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "orders"
}

func CanTransition(current, next OrderStatus) bool {
	allowed := map[OrderStatus][]OrderStatus{
		OrderStatusPending: {
			OrderStatusAccepted,
			OrderStatusCanceled,
		},
		OrderStatusAccepted: {
			OrderStatusPreparing,
			OrderStatusCanceled,
		},
		OrderStatusPreparing: {
			OrderStatusReady,
			OrderStatusCanceled,
		},
		OrderStatusReady: {
			OrderStatusDelivering,
		},
		OrderStatusDelivering: {
			OrderStatusDelivered,
		},
	}

	for _, status := range allowed[current] {
		if status == next {
			return true
		}
	}
	return false
}
