package usecase

import (
	"quick_bite/apperror"
	"quick_bite/domains/store"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type UpdateStoreUsecase struct {
	db     *gorm.DB
	logger *zerolog.Logger
}

type UpdateStoreRequest struct {
	CategoryID         uuid.UUID `json:"category_id" validate:"required"`
	Name               string    `json:"name" validate:"required"`
	Description        string    `json:"description"`
	ImageURL           string    `json:"image_url"`
	Address            string    `json:"address" validate:"required"`
	OpeningTime        time.Time `json:"opening_time" validate:"required"`
	ClosingTime        time.Time `json:"closing_time" validate:"required"`
	DeliveryFee        int       `json:"delivery_fee" validate:"gte=0"`
	MinimumOrderAmount int       `json:"minimum_order_amount" validate:"gte=0"`
	IsOpen             bool      `json:"is_open"`
}

func NewUpdateStoreUsecase(db *gorm.DB, logger *zerolog.Logger) *UpdateStoreUsecase {
	return &UpdateStoreUsecase{db: db, logger: logger}
}

func (u *UpdateStoreUsecase) Execute(userID uuid.UUID, req *UpdateStoreRequest) error {
	sRepo := store.NewStoreRepository(u.db)
	s, err := sRepo.GetByOwnerID(userID)
	if err != nil {
		return err
	}
	if s == nil {
		return apperror.ErrNotFound
	}

	s.CategoryID = req.CategoryID
	s.Name = req.Name
	s.Description = req.Description
	s.ImageURL = req.ImageURL
	s.Address = req.Address
	s.OpeningTime = req.OpeningTime
	s.ClosingTime = req.ClosingTime
	s.MinimumOrderAmount = req.MinimumOrderAmount
	s.DeliveryFee = req.DeliveryFee
	s.IsOpen = req.IsOpen
	if err := sRepo.Save(*s); err != nil {
		return err
	}

	return nil
}
