package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	NotFound     = coreerrors.NewDefinition("IDENTITY_ACCOUNT_NOT_FOUND", "Account not found", http.StatusNotFound)
	Conflict     = coreerrors.NewDefinition("IDENTITY_ACCOUNT_CONFLICT", "Account already exists or has changed", http.StatusConflict)
	InvalidState = coreerrors.NewDefinition("IDENTITY_ACCOUNT_STATE_INVALID", "Account state does not permit this operation", http.StatusConflict)
)
