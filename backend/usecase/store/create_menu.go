package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type CreateMenuUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type CreateMenuRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	Price       int    `json:"price" validate:"gte=0"`
	IsAvailable bool   `json:"is_available"`
}

type CreateMenuResponse struct {
	MenuItem CreatedMenuItem `json:"menu_item"`
}

type CreatedMenuItem struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsAvailable bool      `json:"is_available"`
}

func NewCreateMenuUsecase(db *gorm.DB, logger *zerolog.Logger) *CreateMenuUsecase {
	return &CreateMenuUsecase{db: db, logger: logger}
}

func (u *CreateMenuUsecase) Execute(userID uuid.UUID, req *CreateMenuRequest) (*CreateMenuResponse, error) {
	targetStore, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return nil, err
	}
	if targetStore == nil {
		return nil, apperror.ErrNotFound
	}

	item := &menuitem.MenuItem{
		StoreID:     targetStore.ID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		ImageURL:    req.ImageURL,
		IsAvailable: req.IsAvailable,
	}

	if err := menuitem.NewMenuItemRepogitory(u.db).Create(item); err != nil {
		return nil, err
	}

	return &CreateMenuResponse{
		MenuItem: CreatedMenuItem{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Price:       item.Price,
			ImageURL:    item.ImageURL,
			IsAvailable: item.IsAvailable,
		},
	}, nil
}
