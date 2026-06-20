package order

import (
	"net/http"
	"quick_bite/db"
	"quick_bite/sdk"
	usecase "quick_bite/usecase/order"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func ListOrder(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	res, err := usecase.NewListOrderUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

func GetOrder(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	var req usecase.GetOrderRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	res, err := usecase.NewGetOrderUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, &req)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

func CreateOrder(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	var req usecase.CreateOrderRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := usecase.NewCreateOrderUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, req); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
