package cartitem

import (
	"time"

	"github.com/google/uuid"
)

type CartItem struct {
	ID           uuid.UUID `gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	CartID       uuid.UUID `gorm:"column:cart_id;type:char(36);not null;uniqueIndex:idx_cart_menu_item"`
	MenuItemID   uuid.UUID `gorm:"column:menu_item_id;type:char(36);not null;uniqueIndex:idx_cart_menu_item"`
	Quantity     int       `gorm:"column:quantity;not null;check:quantity > 0"`
	PriceAtAdded int       `gorm:"column:price_at_added;not null;check:price_at_added >= 0"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "cart_items"
}
