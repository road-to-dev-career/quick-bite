package orderitem

import (
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID             uuid.UUID `json:"id" gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	OrderID        uuid.UUID `json:"order_id" gorm:"column:order_id;type:char(36);not null"`
	MenuItemID     uuid.UUID `json:"menu_item_id" gorm:"column:menu_item_id;type:char(36);not null"`
	MenuItemName   string    `json:"menu_item_name" gorm:"column:menu_item_name;size:255;not null"`
	Quantity       int       `json:"quantity" gorm:"column:quantity;not null;check:quantity > 0"`
	PriceAtOrdered int       `json:"price_at_ordered" gorm:"column:price_at_ordered;not null;check:price_at_ordered >= 0"`
	CreatedAt      time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "order_items"
}
