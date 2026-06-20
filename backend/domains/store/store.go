package store

import (
	"quick_bite/domains/categories"
	"quick_bite/domains/menuitem"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	ID                 uuid.UUID            `json:"id" gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	OwnerUserID        uuid.UUID            `json:"owner_user_id" gorm:"column:owner_user_id;type:char(36);not null"`
	CategoryID         uuid.UUID            `json:"category_id" gorm:"column:category_id;type:char(36);not null"`
	Category           *categories.Category `json:"category,omitempty" gorm:"-"`
	Name               string               `json:"name" gorm:"column:name;size:255;not null"`
	Description        string               `json:"description" gorm:"column:description;type:text"`
	ImageURL           string               `json:"image_url" gorm:"column:image_url;type:text"`
	Address            string               `json:"address" gorm:"column:address;type:text;not null"`
	OpeningTime        time.Time            `json:"opening_time" gorm:"column:opening_time;not null"`
	ClosingTime        time.Time            `json:"closing_time" gorm:"column:closing_time;not null"`
	DeliveryFee        int                  `json:"delivery_fee" gorm:"column:delivery_fee;not null"`
	MinimumOrderAmount int                  `json:"minimum_order_amount" gorm:"column:minimum_order_amount;not null"`
	IsOpen             bool                 `json:"is_open" gorm:"column:is_open;not null"`
	MenuItems          []*menuitem.MenuItem `json:"menu_items,omitempty" gorm:"-"`
	CreatedAt          time.Time            `json:"created_at" gorm:"column:created_at;not null"`
	UpdatedAt          time.Time            `json:"updated_at" gorm:"column:updated_at;not null"`
}

func TableName() string {
	return "stores"
}
