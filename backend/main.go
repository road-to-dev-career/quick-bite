package main

import (
	"quick_bite/db"
	"quick_bite/domains/users"
	"quick_bite/handlers/auth"
	"quick_bite/handlers/cart"
	"quick_bite/handlers/courier"
	"quick_bite/handlers/order"
	"quick_bite/handlers/store"
	"quick_bite/handlers/upload"
	"quick_bite/sdk"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	authMiddleware "quick_bite/middleware/auth"
	echoMiddleware "quick_bite/middleware/echo"
)

func main() {

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.HTTPErrorHandler = echoMiddleware.CustomHTTPErrorHandler()
	e.Validator = sdk.NewCustomValidator()

	err := db.SetupDB()
	if err != nil {
		e.Logger.Error("Failed to connect to database", "error", err.Error())
		return
	}

	err = sdk.LoggerSetup()

	if err != nil {
		e.Logger.Error("failed to connect to logger", "error", err.Error())
		panic(err)
	}

	e.GET("/", func(c *echo.Context) error {
		return c.String(200, "Hello world")
	})

	authGroup := e.Group("/auth")
	auth.SetUp(authGroup)

	customerGroup := e.Group("")
	customerGroup.Use(authMiddleware.JWTAuthMidlleware())
	customerGroup.Use(authMiddleware.RequireRole(users.Customer))
	store.SetUpCustomer(customerGroup)
	cart.SetUp(customerGroup)
	order.SetUp(customerGroup)

	storeOwnerGroup := e.Group("")
	storeOwnerGroup.Use(authMiddleware.JWTAuthMidlleware())
	storeOwnerGroup.Use(authMiddleware.RequireRole(users.StoreOwner))
	store.SetUpOwner(storeOwnerGroup)

	uploadGroup := e.Group("")
	uploadGroup.Use(authMiddleware.JWTAuthMidlleware())
	upload.SetUp(uploadGroup)

	courierGroup := e.Group("")
	courierGroup.Use(authMiddleware.JWTAuthMidlleware())
	courierGroup.Use(authMiddleware.RequireRole(users.Courier))
	courier.SetUp(courierGroup)
	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("Failed to start server", "error", err.Error())
	}
}
