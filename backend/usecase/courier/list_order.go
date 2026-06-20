package usecase

import (
	"quick_bite/domains/order"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type CourierOrdersUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewCourierOrdersUsecase(db *gorm.DB, logger *zerolog.Logger) *CourierOrdersUsecase {
	return &CourierOrdersUsecase{db: db, logger: logger}
}

func (u *CourierOrdersUsecase) Execute(userID uuid.UUID) ([]*order.Order, error) {
	os, err := ListAvailableForCourier(u.db)
	if err != nil {
		return nil, err
	}

	return os, nil
}
