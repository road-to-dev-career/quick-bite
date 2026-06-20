package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type DeleteMenuUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type DeleteMenuRequest struct {
	MenuID uuid.UUID `param:"menuID" validate:"required"`
}

func NewDeleteMenuUsecase(db *gorm.DB, logger *zerolog.Logger) *DeleteMenuUsecase {
	return &DeleteMenuUsecase{db: db, logger: logger}
}

func (u *DeleteMenuUsecase) Execute(userID uuid.UUID, req *DeleteMenuRequest) error {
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

	if err := menuitem.NewMenuItemRepogitory(u.db).Delete(item); err != nil {
		return err
	}

	return nil
}
