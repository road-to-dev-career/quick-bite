package cart

import (
	"quick_bite/domains/cartitem"
	"time"

	"github.com/google/uuid"
)

type Cart struct {
	ID        uuid.UUID            `gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	UserID    uuid.UUID            `gorm:"column:user_id;type:char(36);uniqueIndex;not null"`
	StoreID   uuid.UUID            `gorm:"column:store_id;type:char(36);not null"`
	CartItems []*cartitem.CartItem `gorm:"-"`
	CreatedAt time.Time            `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time            `gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "carts"
}
