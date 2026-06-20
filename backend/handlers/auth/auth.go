package auth

import (
	"fmt"
	"net/http"
	"quick_bite/db"
	"quick_bite/domains/users"
	"quick_bite/sdk"
	authusecase "quick_bite/usecase/auth"
	"time"

	"github.com/labstack/echo/v5"
)

// ログインは
// ユーザーとパスワードのチェック
// okならjwtトークンの発行

func Login(e *echo.Context) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest

	if err := e.Bind(&req); err != nil {
		fmt.Println("Failed to bind request", "error", err.Error())
		return e.JSON(400, map[string]string{"error": "Invalid request"})
	}

	repo := users.NewUserRepository(db.GetDB())
	uc := authusecase.NewAuthUsecase(repo)

	user, err := uc.Login(req.Email, req.Password)
	if err != nil {
		return e.JSON(401, map[string]string{"error": "Invalid email or password"})
	}

	// JWT トークンの発行
	token, err := sdk.GenerateJWT(user.ID)
	if err != nil {
		return e.JSON(500, map[string]string{"error": "Failed to generate token"})
	}

	var cookie = new(http.Cookie)
	cookie.Name = "access_token"
	cookie.Value = token
	cookie.Path = "/"
	cookie.HttpOnly = true
	e.SetCookie(cookie)

	return e.JSON(200, map[string]string{"message": "Login successful"})
}

func LogOut(e *echo.Context) error {
	e.SetCookie(&http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})
	return e.JSON(200, map[string]string{"message": "Logout successful"})
}
