package usecase

import (
	"quick_bite/domains/order"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type CourierOrderUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type CourierOrderRequest struct {
	OrderID uuid.UUID `param:"orderID"`
}

func NewCourierOrderUsecase(db *gorm.DB, logger *zerolog.Logger) *CourierOrderUsecase {
	return &CourierOrderUsecase{db: db, logger: logger}
}

func (u *CourierOrderUsecase) Execute(userID uuid.UUID, req CourierOrderRequest) (*order.Order, error) {
	// 配達なので、roleは 配達
	// orderIDで取得
	// アサインされてない or 自分のアサイン かつready

	cOrder, err := GetCourierOrder(u.db, req.OrderID, userID)
	if err != nil {
		return nil, err
	}

	return cOrder, nil
}
