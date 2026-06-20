package db

import (
	"fmt"
	"quick_bite/domains/categories"
	"quick_bite/domains/menuitem"
	"quick_bite/domains/store"
	"quick_bite/domains/users"
	"quick_bite/sdk"
	"time"

	"github.com/google/uuid"
)

func Seed() error {

	err := SetupDB()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	d := GetDB()

	// カテゴリ
	categoriesSlice := make([]categories.Category, 0)
	for i := 0; i < 3; i++ {
		c := categories.Category{
			ID:        uuid.New(),
			Name:      fmt.Sprintf("Category %d", i+1),
			Slug:      fmt.Sprintf("category-%d", i+1),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := d.Create(&c).Error; err != nil {
			return fmt.Errorf("failed to create category: %w", err)
		}
		categoriesSlice = append(categoriesSlice, c)
	}

	// ユーザー

	usersSlice := make([]users.User, 0)
	for i := 0; i < 3; i++ {
		u := users.User{
			ID:        uuid.New(),
			Name:      fmt.Sprintf("User %d", i+1),
			Email:     fmt.Sprintf("user%d@example.com", i+1),
			Password:  sdk.EncryptPassword("password"), // 本番環境ではハッシュ化する必要があります
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := d.Create(&u).Error; err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}
		usersSlice = append(usersSlice, u)
	}

	fmt.Println("usersSlice[i].ID", usersSlice[0].ID)
	fmt.Println("categoriesSlice[i].ID", categoriesSlice[0].ID)

	storeSlice := make([]store.Store, 0)
	// 店舗
	for i := 0; i < 3; i++ {
		s := store.Store{
			ID:                 uuid.New(),
			OwnerUserID:        usersSlice[i].ID,
			CategoryID:         categoriesSlice[i].ID,
			Name:               fmt.Sprintf("Store %d", i+1),
			Description:        fmt.Sprintf("Description for Store %d", i+1),
			ImageURL:           fmt.Sprintf("https://example.com/store%d.jpg", i+1),
			Address:            fmt.Sprintf("Address for Store %d", i+1),
			OpeningTime:        time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC),
			ClosingTime:        time.Date(2026, 6, 12, 21, 0, 0, 0, time.UTC),
			DeliveryFee:        500,
			MinimumOrderAmount: 1000,
			IsOpen:             true,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}
		if err := d.Create(&s).Error; err != nil {
			return fmt.Errorf("failed to create store: %w", err)
		}

		storeSlice = append(storeSlice, s)
	}

	// menuItmes

	for i := 0; i < 3; i++ {
		m := menuitem.MenuItem{
			StoreID:     storeSlice[i].ID,
			Name:        fmt.Sprintf("Menu item %d", i+1),
			Description: fmt.Sprintf("description %d", i+1),
			Price:       800,
			ImageURL:    "urlxxx",
			IsAvailable: true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := d.Create(&m).Error; err != nil {
			return fmt.Errorf("failed to create store: %w", err)
		}
	}

	return nil
}
