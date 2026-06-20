package echo

import (
	"errors"
	"strings"
	"unicode"

	"quick_bite/apperror"
	"quick_bite/sdk"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

func CustomHTTPErrorHandler() echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		handleAppError(c, err)
	}
}

func handleAppError(c *echo.Context, err error) {
	var appErr *apperror.AppError
	var ve validator.ValidationErrors

	if errors.As(err, &ve) {
		fields := make(map[string]string, len(ve))
		for _, fieldErr := range ve {
			fields[toSnakeCase(fieldErr.Field())] = validationMessage(fieldErr)
		}

		if jsonErr := c.JSON(apperror.ErrInvalidInput.Status, map[string]any{
			"code":    apperror.ErrInvalidInput.Code,
			"message": apperror.ErrInvalidInput.Message,
			"fields":  fields,
		}); jsonErr != nil {
			sdk.GetLogger().Error().Err(jsonErr).Msg("failed to write validation error response")
		}
		return
	}

	if !errors.As(err, &appErr) {
		sdk.GetLogger().Error().Err(err).Msg("unexpected error")
		appErr = apperror.ErrInternalServer
	} else {
		sdk.GetLogger().Error().Err(err).Msg(appErr.Code)
	}

	if jsonErr := c.JSON(appErr.Status, map[string]string{
		"code":    appErr.Code,
		"message": appErr.Message,
	}); jsonErr != nil {
		sdk.GetLogger().Error().Err(jsonErr).Msg("failed to write error response")
	}
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "必須です"
	case "gte":
		return fe.Param() + "以上で入力してください"
	case "gt":
		return fe.Param() + "より大きい値を入力してください"
	default:
		return "入力値が不正です"
	}
}

func toSnakeCase(value string) string {
	var builder strings.Builder
	for i, r := range value {
		if unicode.IsUpper(r) {
			if i > 0 {
				builder.WriteByte('_')
			}
			builder.WriteRune(unicode.ToLower(r))
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}
