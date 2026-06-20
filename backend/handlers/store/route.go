package store

import "github.com/labstack/echo/v5"

func SetUpCustomer(e *echo.Group) {
	e.GET("/stores", List)
	e.GET("/stores/:id", Get)
	e.GET("/stores/:store_id/menu_items", MenuItemList)
}

func SetUpOwner(e *echo.Group) {
	e.GET("/store", GetOwnStore)
	e.GET("/store/orders", OrderList)
	e.GET("/store/menus", MenuList)
	e.POST("/store/menus", CreateMenu)
	e.PUT("/store/menus/:menuID", UpdateMenu)
	e.DELETE("/store/menus/:menuID", DeleteMenu)
	e.PUT("/store", UpdateStore)
	e.GET("/store/orders/:orderID", GetOrder)
	e.PATCH("/store/orders/:orderID/status", UpdateOrderStaus)
}
