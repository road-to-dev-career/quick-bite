package upload

import "github.com/labstack/echo/v5"

func SetUp(e *echo.Group) {
	e.POST("/uploads/images", UploadImage)
}
