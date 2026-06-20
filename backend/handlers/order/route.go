package order

import "github.com/labstack/echo/v5"

func SetUp(e *echo.Group) {
	e.GET("/orders", ListOrder)
	e.GET("/orders/:orderID", GetOrder)
	e.POST("/orders", CreateOrder)
}
