package courier

import (
	"net/http"
	"quick_bite/db"
	"quick_bite/sdk"
	usecase "quick_bite/usecase/courier"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func CourierOeder(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.CourierOrderRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	res, err := usecase.NewCourierOrderUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, req)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

func CourierOrders(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	res, err := usecase.NewCourierOrdersUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

func AssignCourier(c *echo.Context) error {

	// userID orderID
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.AssignCourierRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	err := usecase.NewAssignCourierUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, req)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func DeliveredOrder(c *echo.Context) error {
	// 配達のステータス更新
	// 注文のステータス更新
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.DeliveredOrderRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := usecase.NewDeliveredOrderUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, req); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
