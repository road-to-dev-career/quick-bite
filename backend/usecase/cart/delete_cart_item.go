package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type DeleteCartItemUsecase struct {
	db     *gorm.DB
	logger zerolog.Logger
}

type DeleteCartItemRequest struct {
	CartItemID uuid.UUID `param:"cartItemID"`
}

func NewDeleteCartItemUsecase(db *gorm.DB, logger zerolog.Logger) *DeleteCartItemUsecase {
	return &DeleteCartItemUsecase{db: db, logger: logger}
}

func (u *DeleteCartItemUsecase) Execute(userID, id uuid.UUID) error {

	itemRepo := cartitem.NewCartItemRepogitory(u.db)
	item, err := itemRepo.Get(id)
	if err != nil {
		return err
	}
	if item == nil {
		return apperror.ErrNotFound
	}

	c, err := cart.NewCartRepogitory(u.db).GetByUserID(userID)
	if err != nil {
		return err
	}

	if c == nil {
		return apperror.ErrNotFound
	}

	if c.ID != item.CartID {
		return apperror.ErrUnauthorized
	}

	if err := itemRepo.Delete(item); err != nil {
		return err
	}

	return nil
}
