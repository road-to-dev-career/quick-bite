package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/store"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type GetOwnStoreUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

func NewGetOwnStoreUsecase(db *gorm.DB, logger *zerolog.Logger) *GetOwnStoreUsecase {
	return &GetOwnStoreUsecase{db: db, logger: logger}
}

func (u *GetOwnStoreUsecase) Execute(userID uuid.UUID) (*store.Store, error) {
	s, err := store.NewStoreRepository(u.db).GetByOwnerID(userID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, apperror.ErrNotFound
	}

	return s, nil
}
