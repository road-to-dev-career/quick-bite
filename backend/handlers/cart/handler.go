package cart

import (
	"net/http"
	"quick_bite/db"
	"quick_bite/sdk"
	usecase "quick_bite/usecase/cart"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func CartGet(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	res, err := usecase.NewGetCartUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

// 追加か
func PostCartItems(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.PostCartItemRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	err := usecase.NewPostCartItemUsecase(db.GetDB(), sdk.GetLogger()).Execute(req, userID)

	if err != nil {
		return err
	}
	return c.JSON(200, map[string]string{"message": "ok"})
}

func PatchCartItems(c *echo.Context) error {

	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.PatchCartItemRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := usecase.NewPatchCartItemUsecase(db.GetDB(), sdk.GetLogger()).Execute(req, userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func DeleteCartItem(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	var req usecase.DeleteCartItemRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := usecase.NewDeleteCartItemUsecase(db.GetDB(), *sdk.GetLogger()).Execute(userID, req.CartItemID); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
