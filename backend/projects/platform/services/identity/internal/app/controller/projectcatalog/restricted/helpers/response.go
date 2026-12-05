package helpers

import (
	"errors"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
)

// WriteResult preserves the restricted catalog status-only failure contract.
func WriteResult[Result any](w http.ResponseWriter, result Result, err error) {
	switch {
	case errors.Is(err, scope.ErrDenied):
		w.WriteHeader(http.StatusForbidden)
	case errors.Is(err, projectcatalog.ErrInvalid):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, projectcatalog.ErrConflict):
		w.WriteHeader(http.StatusConflict)
	case err != nil:
		w.WriteHeader(http.StatusServiceUnavailable)
	default:
		_ = corehttp.WriteSuccess(w, http.StatusOK, result)
	}
}
