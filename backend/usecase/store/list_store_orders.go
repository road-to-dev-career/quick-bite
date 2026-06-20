package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/order"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type ListStoreUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewListStoreUsecase(db *gorm.DB, logger *zerolog.Logger) *ListStoreUsecase {
	return &ListStoreUsecase{db: db, logger: logger}
}

func (u *ListStoreUsecase) Execute(userID uuid.UUID) ([]*order.Order, error) {
	s, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, apperror.ErrNotFound
	}

	if s.OwnerUserID != userID {
		return nil, apperror.ErrForbidden
	}

	// ストアの 注文一覧
	orders, err := order.NewOrderRepogitory(u.db).ListByStoreID(s.ID)
	if err != nil {
		return nil, err
	}

	return orders, nil
}
