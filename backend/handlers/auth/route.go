package auth

import (
	"github.com/labstack/echo/v5"
)

func SetUp(e *echo.Group) {
	e.POST("/login", Login)
	e.POST("/register", Register)
	e.POST("/logout", LogOut)
}
