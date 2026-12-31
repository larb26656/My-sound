package repository

import "github.com/larb26656/My-sound/backend/internal/platform/apperr"

var ErrFileNotPending = apperr.Definition{Kind: apperr.KindConflict, Code: "FILE_NOT_PENDING"}
