package delivery

import (
	"time"

	"github.com/google/uuid"
)

type DeliveryStatus string

const (
	DeliveryStatusAssigned  DeliveryStatus = "assigned"
	DeliveryStatusPickedUp  DeliveryStatus = "picked_up"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
)

type Delivery struct {
	ID            uuid.UUID      `gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	OrderID       uuid.UUID      `gorm:"column:order_id;type:char(36);not null"`
	CourierUserID uuid.UUID      `gorm:"column:courier_user_id;type:char(36);not null"`
	Status        DeliveryStatus `gorm:"column:status;not null"`
	AssignedAt    time.Time      `gorm:"column:assigned_at;not null"`
	PickedUpAt    *time.Time     `gorm:"column:picked_up_at"`
	DeliveredAt   *time.Time     `gorm:"column:delivered_at"`
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "deliveries"
}
