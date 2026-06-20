package cart

import "github.com/labstack/echo/v5"

func SetUp(e *echo.Group) {
	e.GET("/cart", CartGet)
	e.POST("/cart/items", PostCartItems)
	e.PATCH("/cart/items/:cartItemID", PatchCartItems)
	e.DELETE("/cart/items/:cartItemID", DeleteCartItem)
}
