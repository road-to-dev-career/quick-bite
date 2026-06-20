package categories

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CategoryRepogitory struct {
	db *gorm.DB
}

func NewCategoryRepogitory(db *gorm.DB) *CategoryRepogitory {
	return &CategoryRepogitory{db: db}
}

func (c *CategoryRepogitory) List() ([]*Category, error) {
	var categories []*Category
	if err := c.db.Find(&categories).Error; err != nil {
		return nil, err
	}

	return categories, nil
}

func (c *CategoryRepogitory) Get(id uuid.UUID) (*Category, error) {
	var category Category
	if err := c.db.First(&category, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	return &category, nil
}
