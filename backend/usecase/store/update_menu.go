package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type UpdateMenuUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type UpdateMenuRequest struct {
	MenuID      uuid.UUID `param:"menuID"`
	Name        string    `json:"name" validate:"required"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url"`
	Price       int       `json:"price" validate:"gte=0"`
	IsAvailable bool      `json:"is_available"`
}

func NewUpdateMenuUsecase(db *gorm.DB, logger *zerolog.Logger) *UpdateMenuUsecase {
	return &UpdateMenuUsecase{db: db, logger: logger}
}

func (u *UpdateMenuUsecase) Execute(userID uuid.UUID, req *UpdateMenuRequest) error {
	targetStore, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return err
	}
	if targetStore == nil {
		return apperror.ErrNotFound
	}

	item, err := menuitem.NewMenuItemRepogitory(u.db).Get(req.MenuID)
	if err != nil {
		return err
	}
	if item == nil {
		return apperror.ErrNotFound
	}
	if item.StoreID != targetStore.ID {
		return apperror.ErrNotFound
	}

	item.Name = req.Name
	item.Description = req.Description
	item.ImageURL = req.ImageURL
	item.Price = req.Price
	item.IsAvailable = req.IsAvailable

	if err := menuitem.NewMenuItemRepogitory(u.db).Save(item); err != nil {
		return err
	}

	return nil
}
