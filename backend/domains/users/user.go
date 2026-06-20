package users

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	Customer   UserRole = "customer"
	StoreOwner UserRole = "store_owner"
	Courier    UserRole = "courier"
)

type User struct {
	ID        uuid.UUID `json:"id" gorm:"column:id;primaryKey;type:char(36);default:(UUID())"`
	Name      string    `json:"name" gorm:"column:name;size:255;not null"`
	Email     string    `json:"email" gorm:"column:email;size:255;uniqueIndex;not null"`
	Password  string    `json:"password,omitempty" gorm:"column:password;size:255;not null"`
	Role      UserRole  `json:"role" gorm:"column:role;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func TableName() string {
	return "users"
}
