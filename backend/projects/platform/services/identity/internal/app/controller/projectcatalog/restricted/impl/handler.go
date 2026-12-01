package impl

import (
	"errors"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

// catalogHandler preserves the restricted contract: exact POST path, no query,
// verified owning workload before decoding, bounded input, and safe status codes.
func catalogHandler[Request, Result any](path, capability string, dependency any, run func(*http.Request, Request) (Result, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(constants.CacheControl, constants.NoStore)
		if utils.IsNotEqual(r.Method, http.MethodPost) || utils.IsNotEqual(r.URL.Path, path) ||
			utils.IsNotEmpty(r.URL.RawPath) || utils.IsNotEmpty(r.URL.RawQuery) || r.URL.ForceQuery {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if _, err := prepare.OwnerFor(r.Context(), capability); err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if utils.IsNull(dependency) || utils.IsNull(run) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var request Request
		r.Body = http.MaxBytesReader(w, r.Body, constants.MaxCatalogBodyBytes)
		if err := corehttp.DecodeStrictJSON(r, &request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		result, err := run(r, request)
		writeCatalogResult(w, result, err)
	})
}

func writeCatalogResult[Result any](w http.ResponseWriter, result Result, err error) {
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
