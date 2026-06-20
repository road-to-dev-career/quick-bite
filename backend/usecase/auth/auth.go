package auth

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"quick_bite/domains/users"
	"quick_bite/sdk"
)

type AuthUsecase struct {
	repo users.UserRepository
}

func NewAuthUsecase(repo users.UserRepository) *AuthUsecase {
	return &AuthUsecase{repo: repo}
}

func (u *AuthUsecase) Register(name, email, password string) (*users.User, error) {
	if name == "" || email == "" || password == "" {
		return nil, fmt.Errorf("name, email and password are required")
	}

	_, err := u.repo.FindByEmail(email)
	if err == nil {
		return nil, fmt.Errorf("email already registered")
	} else if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}

	hashed := sdk.EncryptPassword(password)
	user := &users.User{
		ID:       uuid.New(),
		Name:     name,
		Email:    email,
		Password: hashed,
		Role:     users.Customer,
	}

	if err := u.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *AuthUsecase) Login(email, password string) (*users.User, error) {
	if email == "" || password == "" {
		return nil, fmt.Errorf("email and password are required")
	}

	user, err := u.repo.FindByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}

	if !sdk.CheckPassword(password, user.Password) {
		return nil, fmt.Errorf("invalid email or password")
	}

	return user, nil
}
