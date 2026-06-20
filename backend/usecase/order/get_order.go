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
	OderID uuid.UUID `param:"orderID"`
}

func (u *GetOrderUsecase) Execute(userID uuid.UUID, req *GetOrderRequest) (*order.Order, error) {
	var o *order.Order
	var err error
	o, err = order.NewOrderRepogitory(u.db).Get(req.OderID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, apperror.ErrNotFound
	}

	if o.UserID != userID {
		return nil, apperror.ErrForbidden
	}

	var user *users.User
	user, err = users.NewUserRepository(u.db).Get(userID)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, apperror.ErrNotFound
	}

	s, err := store.NewStoreRepository(u.db).Get(o.StoreID)
	if err != nil {
		return nil, err
	}

	if s == nil {
		return nil, apperror.ErrNotFound
	}

	items, err := orderitem.NewOrderItemRepogitory(u.db).List(o.ID)

	if err != nil {
		return nil, err
	}

	o.OrderItems = items
	o.User = user
	o.Store = s

	return o, nil
}
