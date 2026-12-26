package domain

import "github.com/larb26656/plot/backend/internal/platform/apperr"

// ErrOrderNotFound identifies a missing Order.
var ErrOrderNotFound = apperr.Definition{Kind: apperr.KindNotFound, Code: "ORDER_NOT_FOUND"}

// ErrInvalidOrder identifies an Order payload that fails validation.
var ErrInvalidOrder = apperr.Definition{Kind: apperr.KindInvalid, Code: "INVALID_ORDER"}
