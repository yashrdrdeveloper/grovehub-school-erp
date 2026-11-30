package constants

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	Invalid     = coreerrors.NewDefinition("AUDIT_RECEIPT_INVALID", "Invalid receipt request", http.StatusBadRequest)
	Unavailable = coreerrors.NewDefinition("AUDIT_RECEIPT_UNAVAILABLE", "Receipt storage unavailable", http.StatusServiceUnavailable)
)
