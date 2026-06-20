package courier

import "github.com/labstack/echo/v5"

func SetUp(e *echo.Group) {
	e.GET("/courier/orders/:orderID", CourierOeder)
	e.GET("/courier/orders", CourierOrders)
	e.PATCH("/courier/orders/:orderID/assign", AssignCourier)
	e.PATCH("/courier/orders/:orderID/deliver", DeliveredOrder)
}
