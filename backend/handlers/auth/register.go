package auth

import (
	"net/http"

	"quick_bite/db"
	"quick_bite/domains/users"
	authusecase "quick_bite/usecase/auth"

	"github.com/labstack/echo/v5"
)

func Register(e *echo.Context) error {
	type RegisterRequest struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req RegisterRequest
	if err := e.Bind(&req); err != nil {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	repo := users.NewUserRepository(db.GetDB())
	uc := authusecase.NewAuthUsecase(repo)
	user, err := uc.Register(req.Name, req.Email, req.Password)
	if err != nil {
		return e.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	// 登録後のレスポンスにはパスワードを含めない
	return e.JSON(http.StatusCreated, map[string]any{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}
