package errorcode

import (
	"net/http"

	coreerrors "grovehub/libs/core/errors"
)

var (
	InvalidRequest = coreerrors.NewDefinition("IDENTITY_REQUEST_INVALID", "Invalid request", http.StatusBadRequest)
	RateLimited    = coreerrors.NewDefinition("IDENTITY_RATE_LIMITED", "Too many requests", http.StatusTooManyRequests)
	Unavailable    = coreerrors.NewDefinition("IDENTITY_UNAVAILABLE", "Authentication service is unavailable", http.StatusServiceUnavailable)
	Internal       = coreerrors.NewDefinition("IDENTITY_INTERNAL", "Identity operation failed", http.StatusInternalServerError)
)
