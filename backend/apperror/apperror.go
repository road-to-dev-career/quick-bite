package apperror

import (
	"net/http"
)

type AppError struct {
	Code    string
	Message string
	Err     error
	Status  int
}

// Error implements error interface
func (ae *AppError) Error() string {
	return ae.Message
}

// Unwrap implements errors.Unwrap
func (ae *AppError) Unwrap() error {
	return ae.Err
}

// NewAppError creates a new AppError
func NewAppError(code, message string, status int, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
		Status:  status,
	}
}

// Common error codes
var (
	ErrInvalidInput = NewAppError(
		"INVALID_INPUT",
		"リクエストが不正です",
		http.StatusBadRequest,
		nil,
	)

	ErrUnauthorized = NewAppError(
		"UNAUTHORIZED",
		"認証に失敗しました",
		http.StatusUnauthorized,
		nil,
	)

	ErrForbidden = NewAppError(
		"FORBIDDEN",
		"アクセスが拒否されました",
		http.StatusForbidden,
		nil,
	)

	ErrNotFound = NewAppError(
		"NOT_FOUND",
		"見つかりません",
		http.StatusNotFound,
		nil,
	)

	ErrInternalServer = NewAppError(
		"INTERNAL_SERVER_ERROR",
		"サーバーエラーが発生しました",
		http.StatusInternalServerError,
		nil,
	)

	ErrConflict = NewAppError(
		"CONFLICT",
		"処理を実行できません",
		http.StatusConflict,
		nil,
	)
)
