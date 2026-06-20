package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/order"
	"quick_bite/domains/store"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type UpdateOrderStatusUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewUpdateOrderStatusUsecase(db *gorm.DB, logger *zerolog.Logger) *UpdateOrderStatusUsecase {
	return &UpdateOrderStatusUsecase{db: db, logger: logger}
}

type UpdateOrderStausRequest struct {
	OrderID uuid.UUID         `param:"orderID"`
	Status  order.OrderStatus `json:"status"`
}

func (u *UpdateOrderStatusUsecase) Execute(userID uuid.UUID, req *UpdateOrderStausRequest) error {
	// ロジック
	// ステータスのチェッっく
	// 遷移のチェック

	oRepo := order.NewOrderRepogitory(u.db)
	o, err := oRepo.Get(req.OrderID)
	if err != nil {
		return err
	}
	if o == nil {
		return apperror.ErrNotFound
	}

	if !order.CanTransition(o.Status, req.Status) {
		return apperror.ErrConflict
	}

	s, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return err
	}
	if s == nil {
		return apperror.ErrNotFound
	}

	if o.StoreID != s.ID {
		return apperror.ErrForbidden
	}

	now := time.Now()
	switch req.Status {
	case order.OrderStatusAccepted:
		o.AcceptedAt = &now
	case order.OrderStatusPreparing:
		o.PreparingAt = &now
	case order.OrderStatusReady:
		o.ReadyAt = &now
	case order.OrderStatusCanceled:
		o.CanceledAt = &now
	default:
		return apperror.ErrInvalidInput

	}

	o.Status = req.Status

	if err := oRepo.Save(*o); err != nil {
		return err
	}
	return nil
}
