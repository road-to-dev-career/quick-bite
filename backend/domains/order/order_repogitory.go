package order

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderRepogitory struct {
	db *gorm.DB
}

func NewOrderRepogitory(db *gorm.DB) *OrderRepogitory {
	return &OrderRepogitory{db: db}
}

func (r *OrderRepogitory) List(userID uuid.UUID) ([]*Order, error) {
	var orders []*Order
	if err := r.db.Order("ordered_at DESC").Find(&orders, "user_id = ?", userID).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepogitory) ListByStoreID(storeID uuid.UUID) ([]*Order, error) {
	var orders []*Order
	if err := r.db.Order("ordered_at DESC").Find(&orders, "store_id = ?", storeID).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepogitory) Create(order Order) error {
	if err := r.db.Create(&order).Error; err != nil {
		return err
	}

	return nil
}

func (r *OrderRepogitory) Get(orderID uuid.UUID) (*Order, error) {
	var order Order
	if err := r.db.First(&order, "id = ?", orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}
	return &order, nil
}

func (r *OrderRepogitory) GetByStoreAndOrderID(orderID, storeID uuid.UUID) (*Order, error) {
	var order Order

	if err := r.db.Where("store_id = ? and id = ?", storeID, orderID).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}
	return &order, nil
}

func (r *OrderRepogitory) Save(order Order) error {
	if err := r.db.Save(&order).Error; err != nil {
		return err
	}

	return nil
}
