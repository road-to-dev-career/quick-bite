package menuitem

import (
	"time"

	"github.com/google/uuid"
)

type MenuItem struct {
	ID          uuid.UUID `gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	StoreID     uuid.UUID `gorm:"column:store_id;type:char(36);not null"`
	Name        string    `gorm:"column:name;size:255;not null"`
	Description string    `gorm:"column:description;type:text"`
	Price       int       `gorm:"column:price;not null;check:price >= 0"`
	ImageURL    string    `gorm:"column:image_url;type:text"`
	IsAvailable bool      `gorm:"column:is_available;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "menu_items"
}
