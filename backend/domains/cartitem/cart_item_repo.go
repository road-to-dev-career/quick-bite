package cartitem

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartItemRepogitory struct {
	db *gorm.DB
}

func NewCartItemRepogitory(db *gorm.DB) *CartItemRepogitory {
	return &CartItemRepogitory{db: db}
}

func (r *CartItemRepogitory) List(cartId uuid.UUID) ([]*CartItem, error) {
	var items []*CartItem
	if err := r.db.Where("cart_id = ?", cartId).Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

func (r *CartItemRepogitory) Get(id uuid.UUID) (*CartItem, error) {
	var item CartItem
	if err := r.db.First(&item, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}
	return &item, nil
}

func (r *CartItemRepogitory) GetByCartIDMenuID(cartID, menuItemID uuid.UUID) (*CartItem, error) {
	var item CartItem
	if err := r.db.Where("cart_id =? AND menu_item_id =?", cartID, menuItemID).First(&item).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &item, nil
}

func (r *CartItemRepogitory) Save(item *CartItem) error {
	if err := r.db.Save(item).Error; err != nil {
		return err
	}
	return nil
}

func (r *CartItemRepogitory) Delete(item *CartItem) error {
	if err := r.db.Delete(item).Error; err != nil {
		return err
	}
	return nil
}

func (r *CartItemRepogitory) DeleteMany(item []*CartItem) error {
	if err := r.db.Delete(item).Error; err != nil {
		return err
	}
	return nil
}
