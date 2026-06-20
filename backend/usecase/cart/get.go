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

type GetCartUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewGetCartUsecase(db *gorm.DB, logger *zerolog.Logger) *GetCartUsecase {
	return &GetCartUsecase{db: db, logger: logger}
}

type GetCartResponse struct {
	Cart GetCart `json:"cart"`
}

type GetCart struct {
	ID          uuid.UUID     `json:"id"`
	Store       GetCartStore  `json:"store"`
	Items       []GetCartItem `json:"items"`
	Subtotal    int           `json:"subtotal"`
	DeliveryFee int           `json:"delivery_fee"`
	TotalAmount int           `json:"total_amount"`
}

type GetCartStore struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	DeliveryFee int       `json:"delivery_fee"`
}

type GetCartItem struct {
	ID           uuid.UUID `json:"id"`
	MenuItemID   uuid.UUID `json:"menu_item_id"`
	Name         string    `json:"name"`
	Quantity     int       `json:"quantity"`
	PriceAtAdded int       `json:"price_at_added"`
	Subtotal     int       `json:"subtotal"`
}

func (u *GetCartUsecase) Execute(userID uuid.UUID) (*GetCartResponse, error) {
	res, err := cart.NewCartRepogitory(u.db).GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, apperror.ErrNotFound
	}

	items, err := cartitem.NewCartItemRepogitory(u.db).List(res.ID)
	if err != nil {
		return nil, err
	}

	storeEntity, err := store.NewStoreRepository(u.db).Get(res.StoreID)
	if err != nil {
		return nil, err
	}
	if storeEntity == nil {
		return nil, apperror.ErrNotFound
	}

	cartItems := make([]GetCartItem, 0, len(items))
	subtotal := 0
	for _, item := range items {
		menuItemEntity, err := menuitem.NewMenuItemRepogitory(u.db).Get(item.MenuItemID)
		if err != nil {
			return nil, err
		}
		if menuItemEntity == nil {
			return nil, apperror.ErrNotFound
		}

		itemSubtotal := item.Quantity * item.PriceAtAdded
		subtotal += itemSubtotal

		cartItems = append(cartItems, GetCartItem{
			ID:           item.ID,
			MenuItemID:   item.MenuItemID,
			Name:         menuItemEntity.Name,
			Quantity:     item.Quantity,
			PriceAtAdded: item.PriceAtAdded,
			Subtotal:     itemSubtotal,
		})
	}

	return &GetCartResponse{
		Cart: GetCart{
			ID: res.ID,
			Store: GetCartStore{
				ID:          storeEntity.ID,
				Name:        storeEntity.Name,
				DeliveryFee: storeEntity.DeliveryFee,
			},
			Items:       cartItems,
			Subtotal:    subtotal,
			DeliveryFee: storeEntity.DeliveryFee,
			TotalAmount: subtotal + storeEntity.DeliveryFee,
		},
	}, nil
}
