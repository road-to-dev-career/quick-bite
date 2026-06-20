package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type PostCartItemUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewPostCartItemUsecase(db *gorm.DB, logger *zerolog.Logger) *PostCartItemUsecase {
	return &PostCartItemUsecase{db: db, logger: logger}
}

type PostCartItemRequest struct {
	MenuItemID uuid.UUID `json:"menu_item_id"`
	Quantity   int       `json:"quantity"`
}

// 一つずつメニューの商品を送るか
func (u *PostCartItemUsecase) Execute(req PostCartItemRequest, userID uuid.UUID) error {

	if req.Quantity <= 0 {
		return apperror.ErrInvalidInput
	}

	cartRepo := cart.NewCartRepogitory(u.db)
	c, err := cartRepo.GetByUserID(userID)
	if err != nil {
		return err
	}

	// カートに入れる時は、複数の列ではなくて、quantityの増減
	menuItem, err := menuitem.NewMenuItemRepogitory(u.db).Get(req.MenuItemID)
	if err != nil {
		return err
	}

	if menuItem == nil {
		return apperror.ErrNotFound
	}

	s, err := store.NewStoreRepository(u.db).Get(menuItem.StoreID)
	if err != nil {
		return err
	}

	if s == nil {
		return apperror.ErrNotFound
	}

	if !s.IsOpen {
		// ここは個別のエラー必要かも
		return apperror.ErrInvalidInput
	}

	if !menuItem.IsAvailable {
		// ここは個別のエラー必要かも
		return apperror.ErrInvalidInput
	}

	if c == nil {
		c = &cart.Cart{
			ID:      uuid.New(),
			UserID:  userID,
			StoreID: menuItem.StoreID,
		}
		err := cart.NewCartRepogitory(u.db).Save(*c)
		if err != nil {
			return err
		}
	}

	if c.StoreID != menuItem.StoreID {
		return apperror.ErrUnauthorized
	}

	cartItem := cartitem.CartItem{
		ID:           uuid.New(),
		CartID:       c.ID,
		MenuItemID:   req.MenuItemID,
		Quantity:     req.Quantity,
		PriceAtAdded: menuItem.Price,
	}

	cartItemRepo := cartitem.NewCartItemRepogitory(u.db)

	existingItem, err := cartItemRepo.GetByCartIDMenuID(c.ID, menuItem.ID)

	if err != nil {
		return err
	}

	if existingItem != nil {
		existingItem.Quantity += req.Quantity
		if err := cartItemRepo.Save(existingItem); err != nil {
			return err
		}
		return nil
	}

	if err := cartItemRepo.Save(&cartItem); err != nil {
		return err
	}
	return nil
}
