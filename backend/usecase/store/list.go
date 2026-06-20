package usecase

import (
	"fmt"
	"quick_bite/domains/categories"
	"quick_bite/domains/store"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

type ListUsecase struct {
	db      *gorm.DB
	loggrer *zerolog.Logger
}

type ListResponse struct {
	Stores []StoreListItem `json:"stores"`
}

type StoreListItem struct {
	ID                 uuid.UUID             `json:"id"`
	Category           StoreCategoryResponse `json:"category"`
	Name               string                `json:"name"`
	Description        string                `json:"description"`
	ImageURL           string                `json:"image_url"`
	Address            string                `json:"address"`
	OpeningTime        time.Time             `json:"opening_time"`
	ClosingTime        time.Time             `json:"closing_time"`
	DeliveryFee        int                   `json:"delivery_fee"`
	MinimumOrderAmount int                   `json:"minimum_order_amount"`
	IsOpen             bool                  `json:"is_open"`
}

type StoreCategoryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

func NewListUsecase(db *gorm.DB, logger *zerolog.Logger) *ListUsecase {
	return &ListUsecase{db: db, loggrer: logger}
}

func (l *ListUsecase) Execute() (*ListResponse, error) {
	stores, err := store.NewStoreRepository(l.db).List()
	if err != nil {
		l.loggrer.Error().Err(err).Msg("stores srr")
		return nil, err
	}

	var cs []*categories.Category
	cs, err = categories.NewCategoryRepogitory(l.db).List()

	if err != nil {
		return nil, err
	}

	categoryMap := make(map[uuid.UUID]*categories.Category, len(stores))

	for i := range cs {
		fmt.Println("==cs[i]", cs[i])
		categoryMap[cs[i].ID] = cs[i]
	}

	items := make([]StoreListItem, 0, len(stores))
	for i := range stores {
		category := categoryMap[stores[i].CategoryID]
		item := StoreListItem{
			ID:                 stores[i].ID,
			Name:               stores[i].Name,
			Description:        stores[i].Description,
			ImageURL:           stores[i].ImageURL,
			Address:            stores[i].Address,
			OpeningTime:        stores[i].OpeningTime,
			ClosingTime:        stores[i].ClosingTime,
			DeliveryFee:        stores[i].DeliveryFee,
			MinimumOrderAmount: stores[i].MinimumOrderAmount,
			IsOpen:             stores[i].IsOpen,
		}

		if category != nil {
			item.Category = StoreCategoryResponse{
				ID:   category.ID,
				Name: category.Name,
				Slug: category.Slug,
			}
		}
		items = append(items, item)
	}

	return &ListResponse{Stores: items}, nil
}
