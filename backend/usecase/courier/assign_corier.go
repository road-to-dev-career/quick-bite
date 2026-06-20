package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/delivery"
	"quick_bite/domains/order"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type AssignCourierUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type AssignCourierRequest struct {
	OrderID uuid.UUID `param:"orderID"`
}

func NewAssignCourierUsecase(db *gorm.DB, logger *zerolog.Logger) *AssignCourierUsecase {
	return &AssignCourierUsecase{db: db, logger: logger}
}

func (u *AssignCourierUsecase) Execute(userID uuid.UUID, req AssignCourierRequest) error {
	// アサインする
	// orderを取得する

	txErr := u.db.Transaction(func(tx *gorm.DB) error {
		orderRepo := order.NewOrderRepogitory(tx)
		o, err := orderRepo.Get(req.OrderID)
		if err != nil {
			return err
		}

		if o == nil {
			return apperror.ErrNotFound
		}

		if !order.CanTransition(o.Status, order.OrderStatusDelivering) {
			return apperror.ErrConflict
		}

		existDeliveries, err := delivery.NewDeliveryRepogitory(tx).GetByOrderID(o.ID)
		if err != nil {
			return err
		}
		if existDeliveries != nil {
			return apperror.ErrConflict
		}

		d := delivery.Delivery{
			OrderID:       o.ID,
			CourierUserID: userID,
			Status:        delivery.DeliveryStatusAssigned,
			AssignedAt:    time.Now(),
		}

		if err := delivery.NewDeliveryRepogitory(tx).Create(d); err != nil {
			return err
		}

		o.Status = order.OrderStatusDelivering

		if err := orderRepo.Save(*o); err != nil {
			return err
		}

		return nil
	})

	if txErr != nil {
		return txErr
	}

	return nil
}
