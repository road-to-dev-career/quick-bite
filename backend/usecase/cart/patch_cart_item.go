package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type PatchCartItemUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type PatchCartItemRequest struct {
	CartItemID uuid.UUID `param:"cartItemID"`
	Quantity   int       `json:"quantity"`
}

func NewPatchCartItemUsecase(db *gorm.DB, logger *zerolog.Logger) *PatchCartItemUsecase {
	return &PatchCartItemUsecase{db: db, logger: logger}
}

func (u *PatchCartItemUsecase) Execute(req PatchCartItemRequest, userID uuid.UUID) error {
	if req.Quantity <= 0 {
		return apperror.ErrInvalidInput
	}

	cartItemRepo := cartitem.NewCartItemRepogitory(u.db)
	item, err := cartItemRepo.Get(req.CartItemID)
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

	item.Quantity = req.Quantity

	if err := cartItemRepo.Save(item); err != nil {
		return err
	}

	return nil
}
