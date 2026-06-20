package delivery

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DeliveryRepogitory struct {
	db *gorm.DB
}

func NewDeliveryRepogitory(db *gorm.DB) *DeliveryRepogitory {
	return &DeliveryRepogitory{db: db}
}

func (r *DeliveryRepogitory) GetByOrderID(orderID uuid.UUID) (*Delivery, error) {
	var d Delivery
	if err := r.db.First(&d, "order_id = ?", orderID).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}
	return &d, nil
}

func (r *DeliveryRepogitory) Create(delivery Delivery) error {
	if err := r.db.Create(&delivery).Error; err != nil {
		return err
	}
	return nil
}

func (r *DeliveryRepogitory) Save(delivery Delivery) error {
	if err := r.db.Save(&delivery).Error; err != nil {
		return err
	}
	return nil
}
