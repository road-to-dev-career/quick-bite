package upload

import (
	"fmt"
	"mime"
	"net/http"
	"path/filepath"
	"quick_bite/apperror"
	"quick_bite/sdk"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func UploadImage(c *echo.Context) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return apperror.ErrInvalidInput
	}

	file, err := fileHeader.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	if !strings.HasPrefix(contentType, "image/") {
		return apperror.ErrInvalidInput
	}

	storage, err := sdk.NewStorage(c.Request().Context())
	if err != nil {
		return err
	}

	key := buildObjectKey(fileHeader.Filename, contentType)
	imageURL, err := storage.UploadImage(c.Request().Context(), key, file, contentType)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]string{
		"key":       key,
		"image_url": imageURL,
	})
}

func buildObjectKey(filename, contentType string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		extensions, _ := mime.ExtensionsByType(contentType)
		if len(extensions) > 0 {
			ext = extensions[0]
		}
	}

	if ext == "" {
		ext = ".bin"
	}

	return fmt.Sprintf("uploads/%s%s", uuid.NewString(), ext)
}
