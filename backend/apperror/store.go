package apperror

import "net/http"

var (
	ErrStoreIsNotOpen = NewAppError(
		"STORE_IS_NOT_OPEN",
		"リクエストが不正です",
		http.StatusBadRequest,
		nil,
	)
)
