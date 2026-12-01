package errorcode

import (
	coreerrors "grovehub/libs/core/errors"
	"net/http"
)

var InvalidRequest = coreerrors.NewDefinition("AUDIT_REQUEST_INVALID", "Invalid audit search", http.StatusBadRequest)
var Forbidden = coreerrors.NewDefinition("AUDIT_FORBIDDEN", "Access denied", http.StatusForbidden)
var Internal = coreerrors.NewDefinition("AUDIT_INTERNAL", "Audit operation failed", http.StatusInternalServerError)

// Shared sentinels are owned by the resource error contract, not a service layer.
var ErrForbidden = coreerrors.NewError(Forbidden)
var ErrInvalidSearch = coreerrors.NewError(InvalidRequest)
