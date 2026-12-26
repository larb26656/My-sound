package domain

import "github.com/larb26656/plot/backend/internal/platform/apperr"

// ErrProductNotFound identifies a missing Product.
var ErrProductNotFound = apperr.Definition{Kind: apperr.KindNotFound, Code: "PRODUCT_NOT_FOUND"}

// ErrInvalidProduct identifies a Product payload that fails validation.
var ErrInvalidProduct = apperr.Definition{Kind: apperr.KindInvalid, Code: "INVALID_PRODUCT"}
