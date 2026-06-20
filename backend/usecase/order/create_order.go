package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/cart"
	"quick_bite/domains/cartitem"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/order"
	"quick_bite/domains/orderitem"
	"quick_bite/domains/store"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type CreateOrderUsecase struct {
	cartRepo     CreateOrderCartRepository
	cartItemRepo CreateOrderCartItemRepository
	menuItemRepo CreateOrderMenuItemRepository
	storeRepo    CreateOrderStoreRepository
	txManager    CreateOrderTxManager
	logger       zerolog.Logger
}

type CreateOrderRequest struct {
	DeliveryAddress string `json:"delivery_address"`
}

func NewCreateOrderUsecase(db *gorm.DB, logger *zerolog.Logger) *CreateOrderUsecase {
	return NewCreateOrderUsecaseWithDeps(
		cart.NewCartRepogitory(db),
		cartitem.NewCartItemRepogitory(db),
		menuitem.NewMenuItemRepogitory(db),
		store.NewStoreRepository(db),
		NewGormCreateOrderTxManager(db),
		logger,
	)
}

func NewCreateOrderUsecaseWithDeps(
	cartRepo CreateOrderCartRepository,
	cartItemRepo CreateOrderCartItemRepository,
	menuItemRepo CreateOrderMenuItemRepository,
	storeRepo CreateOrderStoreRepository,
	txManager CreateOrderTxManager,
	logger *zerolog.Logger,
) *CreateOrderUsecase {
	var l zerolog.Logger
	if logger != nil {
		l = *logger
	}

	return &CreateOrderUsecase{
		cartRepo:     cartRepo,
		cartItemRepo: cartItemRepo,
		menuItemRepo: menuItemRepo,
		storeRepo:    storeRepo,
		txManager:    txManager,
		logger:       l,
	}
}

func (u *CreateOrderUsecase) Execute(userID uuid.UUID, req CreateOrderRequest) error {
	// cart取得
	if req.DeliveryAddress == "" {
		return apperror.ErrInvalidInput
	}
	c, err := u.cartRepo.GetByUserID(userID)
	if err != nil {
		return err
	}

	if c == nil {
		return apperror.ErrNotFound
	}

	// cartitem取得
	items, err := u.cartItemRepo.List(c.ID)
	if err != nil {
		return err
	}

	if len(items) <= 0 {
		return apperror.ErrConflict
	}

	// なければエラー
	// storeが営業中かチェック
	s, err := u.storeRepo.Get(c.StoreID)
	if err != nil {
		return err
	}
	if s == nil {
		return apperror.ErrNotFound
	}

	if !s.IsOpen {
		return apperror.ErrStoreIsNotOpen
	}

	var mIds = make([]uuid.UUID, len(items))
	for i := 0; i < len(items); i++ {
		mIds[i] = items[i].MenuItemID
	}

	for i := range mIds {
		res, err := u.menuItemRepo.Get(mIds[i])
		if err != nil {
			return err
		}

		if res == nil {
			return apperror.ErrNotFound
		}

		if !res.IsAvailable {
			return apperror.ErrForbidden
		}
	}
	// menuが販売可能かみる

	sum := 0

	for i := 0; i < len(items); i++ {
		sum += items[i].PriceAtAdded * items[i].Quantity
	}

	// minimum の注文金額を満たす
	if s.MinimumOrderAmount > sum {
		return apperror.ErrMinimumOrderPrie
	}

	txErr := u.txManager.Transaction(func(repos *CreateOrderTxRepositories) error {
		orderID := uuid.New()
		o := order.Order{
			ID:              orderID,
			UserID:          userID,
			StoreID:         s.ID,
			Status:          order.OrderStatusPending,
			DeliveryAddress: req.DeliveryAddress,
			DeliveryFee:     s.DeliveryFee,
			Subtotal:        sum,
			TotalAmount:     sum + s.DeliveryFee,
			OrderedAt:       time.Now(),
		}

		if err := repos.OrderRepo.Create(o); err != nil {
			return err
		}

		orderItems := make([]*orderitem.OrderItem, len(items))

		for i := 0; i < len(items); i++ {
			item := items[i]
			menuItem, err := repos.MenuItemRepo.Get(item.MenuItemID)
			if err != nil {
				return err
			}
			oItem := &orderitem.OrderItem{
				OrderID:        orderID,
				MenuItemID:     menuItem.ID,
				MenuItemName:   menuItem.Name,
				Quantity:       item.Quantity,
				PriceAtOrdered: item.PriceAtAdded,
			}
			orderItems[i] = oItem
		}

		if err := repos.OrderItemRepo.CreateMany(orderItems); err != nil {
			return err
		}

		if err := repos.CartItemRepo.DeleteMany(items); err != nil {
			return err
		}

		if err := repos.CartRepo.Delete(*c); err != nil {
			return err
		}
		return nil
	})

	if txErr != nil {
		return txErr
	}

	// 注文作成
	// item作成
	// cart itemsをリセット
	// cartをリセットする cartとorderは紐付いていないのでリセット

	return nil
}
