package usecase

import (
	"errors"
	"quick_bite/domains/order"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func ListAvailableForCourier(db *gorm.DB) ([]*order.Order, error) {
	var orders []*order.Order

	if err := db.
		Table("orders").
		Joins("LEFT JOIN deliveries ON deliveries.order_id = orders.id").
		Where("orders.status = ?", order.OrderStatusReady).
		Where("deliveries.id IS NULL").
		Order("orders.ordered_at DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}

// // 配達可能な注文詳細
func GetCourierOrder(db *gorm.DB, orderID, courierID uuid.UUID) (*order.Order, error) {
	var o order.Order

	err := db.
		Table("orders AS o").
		Select("o.*").
		Joins("LEFT JOIN deliveries AS d ON d.order_id = o.id").
		Where("o.id = ?", orderID).
		Where(`
			(
				(o.status = ? AND d.id IS NULL)
				OR d.courier_user_id = ?
			)
		`, order.OrderStatusReady, courierID).
		First(&o).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &o, nil
}
