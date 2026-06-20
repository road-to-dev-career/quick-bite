package usecase

import (
	"fmt"
	"quick_bite/apperror"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type ListMenuItemUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type ListMenuItemRequest struct {
	StoreID uuid.UUID `param:"store_id"`
}

type ListMenuItemResponse struct {
	MenuItems []*MenuItem
}

type MenuItem struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsAvailable bool      `json:"is_available"`
}

func NewListMenuItemUsecase(db *gorm.DB, logger *zerolog.Logger) *ListMenuItemUsecase {
	return &ListMenuItemUsecase{db: db, logger: logger}
}

func (l *ListMenuItemUsecase) Execute(storeID uuid.UUID) (*ListMenuItemResponse, error) {

	// store id でmenu itemの取得
	// store_id の owneridを userIDてチェック
	// menu items取得

	fmt.Println("==storeid", storeID)
	store, err := store.NewStoreRepository(l.db).Get(storeID)
	if err != nil {
		return nil, err
	}

	if store == nil {
		return nil, apperror.ErrNotFound
	}

	menuItems, err := menuitem.NewMenuItemRepogitory(l.db).List(storeID)
	if err != nil {
		// ここはerrを普通に返すと、internal err
		return nil, err
	}

	var items = make([]*MenuItem, len(menuItems))

	for i := range menuItems {
		item := MenuItem{
			ID:          menuItems[i].ID,
			Name:        menuItems[i].Name,
			Description: menuItems[i].Description,
			Price:       menuItems[i].Price,
			ImageURL:    menuItems[i].ImageURL,
			IsAvailable: menuItems[i].IsAvailable,
		}
		items[i] = &item
	}

	return &ListMenuItemResponse{
		MenuItems: items,
	}, nil
}
