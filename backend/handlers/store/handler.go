package store

import (
	"fmt"
	"net/http"
	"quick_bite/apperror"
	"quick_bite/db"
	"quick_bite/sdk"
	usecase "quick_bite/usecase/store"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func List(e *echo.Context) error {
	res, err := usecase.NewListUsecase(db.GetDB(), sdk.GetLogger()).Execute()
	if err != nil {
		return err
	}

	return e.JSON(200, res)
}

func OrderList(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	res, err := usecase.NewListStoreUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID)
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

// 店舗がステータスを更新する
func UpdateOrderStaus(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.UpdateOrderStausRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	err := usecase.NewUpdateOrderStatusUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, &req)
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}

func Get(e *echo.Context) error {
	// 認証は userIDでチェック
	// ストアは id のパスパラメーターで取得

	// 認証はmiddlewareで

	var req usecase.GetRequest

	if err := e.Bind(&req); err != nil {
		// ここはinvalid error
		// errCode
		fmt.Println("----www")
		return err
	}

	fmt.Println("==== xxx")

	res, err := usecase.NewGetUsecase(db.GetDB(), sdk.Logger).Execute(req.ID)
	if err != nil {
		return err
	}

	if res == nil {
		return apperror.ErrNotFound
	}

	fmt.Println("res", res)

	return e.JSON(200, map[string]any{"store": res})
}

func MenuItemList(c *echo.Context) error {
	var req usecase.ListMenuItemRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	res, err := usecase.NewListMenuItemUsecase(db.GetDB(), sdk.GetLogger()).Execute(req.StoreID)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

func GetOwnStore(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	res, err := usecase.NewGetOwnStoreUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID)
	if err != nil {
		return err
	}
	return c.JSON(200, res)
}

func UpdateStore(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	var req usecase.UpdateStoreRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	// バリデーション
	if err := c.Validate(req); err != nil {
		return err
	}

	err := usecase.NewUpdateStoreUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, &req)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func MenuList(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)
	res, err := usecase.NewMenuListUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID)
	if err != nil {
		return err
	}

	return c.JSON(200, res)
}

func CreateMenu(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.CreateMenuRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	res, err := usecase.NewCreateMenuUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, &req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, res)
}

func UpdateMenu(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.UpdateMenuRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	if err := usecase.NewUpdateMenuUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, &req); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func DeleteMenu(c *echo.Context) error {
	userID := c.Get("UserID").(uuid.UUID)

	var req usecase.DeleteMenuRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(req); err != nil {
		return err
	}

	if err := usecase.NewDeleteMenuUsecase(db.GetDB(), sdk.GetLogger()).Execute(userID, &req); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
