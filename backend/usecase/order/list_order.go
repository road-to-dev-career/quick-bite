package usecase

import (
	"fmt"
	"quick_bite/domains/order"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type ListOrderUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewListOrderUsecase(db *gorm.DB, logger *zerolog.Logger) *ListOrderUsecase {
	return &ListOrderUsecase{db: db, logger: logger}
}

func (u *ListOrderUsecase) Execute(userID uuid.UUID) ([]*order.Order, error) {

	fmt.Print("---user", userID)
	orders, err := order.NewOrderRepogitory(u.db).List(userID)
	if err != nil {
		return nil, err
	}

	return orders, nil
}
