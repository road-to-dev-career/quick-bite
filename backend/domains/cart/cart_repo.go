package cart

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CartRepogitory struct {
	db *gorm.DB
}

func NewCartRepogitory(db *gorm.DB) *CartRepogitory {
	return &CartRepogitory{db: db}
}

func (r *CartRepogitory) GetByUserID(userID uuid.UUID) (*Cart, error) {
	var cart Cart
	if err := r.db.First(&cart, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &cart, nil
}

// 更新もこれでいける
func (r *CartRepogitory) Save(cart Cart) error {
	if err := r.db.Save(&cart).Error; err != nil {
		return err
	}
	return nil
}

func (r *CartRepogitory) Delete(cart Cart) error {
	if err := r.db.Delete(&cart).Error; err != nil {
		return err
	}
	return nil
}
