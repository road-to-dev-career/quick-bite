package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/order"
	"quick_bite/domains/orderitem"
	"quick_bite/domains/store"
	"quick_bite/domains/users"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type GetOrderUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewGetOrderUsecase(db *gorm.DB, logger *zerolog.Logger) *GetOrderUsecase {
	return &GetOrderUsecase{db: db, logger: logger}
}

type GetOrderRequest struct {
	OrderID uuid.UUID `param:"orderID"`
}

func (u *GetOrderUsecase) Execute(userID uuid.UUID, req *GetOrderRequest) (*order.Order, error) {
	s, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, apperror.ErrNotFound
	}

	o, err := order.NewOrderRepogitory(u.db).GetByStoreAndOrderID(req.OrderID, s.ID)
	if err != nil {
		return nil, err
	}

	if o == nil {
		return nil, apperror.ErrNotFound
	}

	user, err := users.NewUserRepository(u.db).Get(o.UserID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, apperror.ErrNotFound
	}

	items, err := orderitem.NewOrderItemRepogitory(u.db).List(o.ID)
	if err != nil {
		return nil, err
	}

	o.Store = s
	o.OrderItems = items
	o.User = user

	return o, nil
}
