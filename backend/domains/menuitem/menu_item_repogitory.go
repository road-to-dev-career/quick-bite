package menuitem

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MenuItemRepogitory struct {
	db *gorm.DB
}

func NewMenuItemRepogitory(db *gorm.DB) *MenuItemRepogitory {
	return &MenuItemRepogitory{db: db}
}

func (r *MenuItemRepogitory) List(storeID uuid.UUID) ([]*MenuItem, error) {
	var items []*MenuItem
	if err := r.db.Where("store_id = ?", storeID).Find(&items).Error; err != nil {
		// 普通のエラー
		return nil, err
	}

	return items, nil
}

func (r *MenuItemRepogitory) Get(id uuid.UUID) (*MenuItem, error) {
	var menuItem MenuItem
	if err := r.db.First(&menuItem, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &menuItem, nil
}

func (r *MenuItemRepogitory) Create(item *MenuItem) error {
	if err := r.db.Create(item).Error; err != nil {
		return err
	}
	return nil
}

func (r *MenuItemRepogitory) Save(item *MenuItem) error {
	if err := r.db.Save(item).Error; err != nil {
		return err
	}
	return nil
}

func (r *MenuItemRepogitory) Delete(item *MenuItem) error {
	if err := r.db.Delete(item).Error; err != nil {
		return err
	}
	return nil
}
