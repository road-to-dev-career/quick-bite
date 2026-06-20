package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type MenuListUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewMenuListUsecase(db *gorm.DB, logger *zerolog.Logger) *MenuListUsecase {
	return &MenuListUsecase{db: db, logger: logger}
}

type MenuListResponse struct {
	MenuItems []StoreMenuItem `json:"menu_items"`
}

type StoreMenuItem struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsAvailable bool      `json:"is_available"`
}

func (u *MenuListUsecase) Execute(userID uuid.UUID) (*MenuListResponse, error) {
	targetStore, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return nil, err
	}
	if targetStore == nil {
		return nil, apperror.ErrNotFound
	}

	items, err := menuitem.NewMenuItemRepogitory(u.db).List(targetStore.ID)
	if err != nil {
		return nil, err
	}

	menuItems := make([]StoreMenuItem, 0, len(items))
	for _, item := range items {
		menuItems = append(menuItems, StoreMenuItem{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Price:       item.Price,
			ImageURL:    item.ImageURL,
			IsAvailable: item.IsAvailable,
		})
	}

	return &MenuListResponse{
		MenuItems: menuItems,
	}, nil
}
