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

type DeliveredOrderUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type DeliveredOrderRequest struct {
	OrderID uuid.UUID `param:"orderID"`
}

func NewDeliveredOrderUsecase(db *gorm.DB, logger *zerolog.Logger) *DeliveredOrderUsecase {
	return &DeliveredOrderUsecase{db: db, logger: logger}
}

func (u *DeliveredOrderUsecase) Execute(userID uuid.UUID, req DeliveredOrderRequest) error {

	txErr := u.db.Transaction(func(tx *gorm.DB) error {
		cO, err := GetCourierOrder(tx, req.OrderID, userID)
		if err != nil {
			return err
		}
		if cO == nil {
			return apperror.ErrNotFound
		}

		dRepo := delivery.NewDeliveryRepogitory(tx)
		d, err := dRepo.GetByOrderID(cO.ID)
		if err != nil {
			return err
		}
		if d == nil {
			return apperror.ErrNotFound
		}

		if d.Status != delivery.DeliveryStatusAssigned {
			return apperror.ErrConflict
		}

		d.Status = delivery.DeliveryStatusDelivered
		t := time.Now()
		d.DeliveredAt = &t

		if err := dRepo.Save(*d); err != nil {
			return err
		}

		oRepo := order.NewOrderRepogitory(tx)
		o, err := oRepo.Get(req.OrderID)
		if err != nil {
			return err
		}
		if o == nil {
			return apperror.ErrNotFound
		}

		if !order.CanTransition(o.Status, order.OrderStatusDelivered) {
			return apperror.ErrConflict
		}

		o.Status = order.OrderStatusDelivered

		if err := oRepo.Save(*o); err != nil {
			return err
		}
		return nil
	})

	if txErr != nil {
		return txErr
	}

	return nil
}
