package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	InvalidRequest = coreerrors.NewDefinition("AUDIT_REQUEST_INVALID", "Invalid audit search", http.StatusBadRequest)
	Forbidden      = coreerrors.NewDefinition("AUDIT_FORBIDDEN", "Access denied", http.StatusForbidden)
	Internal       = coreerrors.NewDefinition("AUDIT_INTERNAL", "Audit operation failed", http.StatusInternalServerError)
)

// Shared sentinels are owned by the resource error contract, not a service layer.
var (
	ErrForbidden     = coreerrors.NewError(Forbidden)
	ErrInvalidSearch = coreerrors.NewError(InvalidRequest)
)
