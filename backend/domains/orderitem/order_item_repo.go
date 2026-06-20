package orderitem

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderItemRepogitory struct {
	db *gorm.DB
}

func NewOrderItemRepogitory(db *gorm.DB) *OrderItemRepogitory {
	return &OrderItemRepogitory{db: db}
}

func (r *OrderItemRepogitory) List(orderID uuid.UUID) ([]*OrderItem, error) {
	var orderItems []*OrderItem
	if err := r.db.Find(&orderItems, "order_id = ?", orderID).Error; err != nil {
		return nil, err
	}
	return orderItems, nil
}

func (r *OrderItemRepogitory) Create(item OrderItem) error {
	if err := r.db.Create(&item).Error; err != nil {
		return err
	}
	return nil
}

func (r *OrderItemRepogitory) CreateMany(item []*OrderItem) error {
	if err := r.db.Create(&item).Error; err != nil {
		return err
	}
	return nil
}
