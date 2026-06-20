package auth

import (
	"fmt"
	"quick_bite/sdk"

	"github.com/labstack/echo/v5"
)

var skipPaths = []string{"/auth/login", "/auth/register"}

func JWTAuthMidlleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(e *echo.Context) error {
			for _, path := range skipPaths {
				if e.Path() == path {
					return next(e)
				}
			}

			// クッキーからトークンを取得する
			cookie, err := e.Cookie("access_token")

			if err != nil {
				return e.JSON(401, map[string]string{"error": "Unauthorized"})
			}

			tokenStr := cookie.Value

			userID, err := sdk.ValidateJWT(tokenStr)
			if err != nil {
				fmt.Println("Failed to validate token", "error", err.Error())
				return e.JSON(401, map[string]string{"error": "Unauthorized"})
			}

			e.Set("UserID", userID)

			return next(e)
		}
	}
}
