package store

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StoreRepository struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) *StoreRepository {
	return &StoreRepository{db: db}
}

func (r *StoreRepository) List() ([]*Store, error) {
	var stores []*Store
	if err := r.db.Find(&stores).Error; err != nil {
		return nil, err
	}
	return stores, nil
}

func (r *StoreRepository) Get(id uuid.UUID) (*Store, error) {
	var store Store

	if err := r.db.First(&store, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &store, nil
}

func (r *StoreRepository) GetByOwnerID(ownerID uuid.UUID) (*Store, error) {
	var store Store

	if err := r.db.First(&store, "owner_user_id = ?", ownerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &store, nil
}

func (r *StoreRepository) Save(s Store) error {
	if err := r.db.Save(&s).Error; err != nil {
		return err
	}
	return nil
}
