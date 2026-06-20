package usecase

import (
	"errors"
	"quick_bite/domains/categories"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type GetUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type GetRequest struct {
	ID uuid.UUID `param:"id"`
}

type GetResponse struct {
	ID                 uuid.UUID             `json:"id"`
	Category           GetCategoryResponse   `json:"category"`
	Name               string                `json:"name"`
	Description        string                `json:"description"`
	ImageURL           string                `json:"image_url"`
	Address            string                `json:"address"`
	OpeningTime        time.Time             `json:"opening_time"`
	ClosingTime        time.Time             `json:"closing_time"`
	DeliveryFee        int                   `json:"delivery_fee"`
	MinimumOrderAmount int                   `json:"minimum_order_amount"`
	IsOpen             bool                  `json:"is_open"`
	MenuItems          []GetMenuItemResponse `json:"menu_items"`
}

type GetCategoryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type GetMenuItemResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsAvailable bool      `json:"is_available"`
}

func NewGetUsecase(db *gorm.DB, logger *zerolog.Logger) *GetUsecase {
	return &GetUsecase{db: db, logger: logger}
}

func (l *GetUsecase) Execute(id uuid.UUID) (*GetResponse, error) {
	var targetStore store.Store
	if err := l.db.First(&targetStore, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	category, err := categories.NewCategoryRepogitory(l.db).Get(targetStore.CategoryID)

	if err != nil {
		return nil, err
	}

	items, err := menuitem.NewMenuItemRepogitory(l.db).List(targetStore.ID)
	if err != nil {
		return nil, err
	}

	menuItems := make([]GetMenuItemResponse, 0, len(items))
	for _, item := range items {
		menuItems = append(menuItems, GetMenuItemResponse{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Price:       item.Price,
			ImageURL:    item.ImageURL,
			IsAvailable: item.IsAvailable,
		})
	}

	return &GetResponse{
		ID: targetStore.ID,
		Category: GetCategoryResponse{
			ID:   category.ID,
			Name: category.Name,
			Slug: category.Slug,
		},
		Name:               targetStore.Name,
		Description:        targetStore.Description,
		ImageURL:           targetStore.ImageURL,
		Address:            targetStore.Address,
		OpeningTime:        targetStore.OpeningTime,
		ClosingTime:        targetStore.ClosingTime,
		DeliveryFee:        targetStore.DeliveryFee,
		MinimumOrderAmount: targetStore.MinimumOrderAmount,
		IsOpen:             targetStore.IsOpen,
		MenuItems:          menuItems,
	}, nil
}
