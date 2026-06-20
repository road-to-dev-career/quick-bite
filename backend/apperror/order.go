package apperror

import "net/http"

var (
	ErrMinimumOrderPrie = NewAppError(
		"MINIMUM_ORDER_PRICE",
		"リクエストが不正です",
		http.StatusBadRequest,
		nil,
	)
)
