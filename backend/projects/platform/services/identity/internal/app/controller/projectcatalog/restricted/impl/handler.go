package impl

import (
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/controller/constants"
	"grovehub/services/identity/internal/app/controller/projectcatalog/restricted/helpers"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

// catalogHandler preserves the restricted contract: exact POST path, no query,
// verified owning workload before decoding, bounded input, and safe status codes.
func catalogHandler[Request, Result any](path, capability string, dependency any, run func(*http.Request, Request) (Result, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(constants.CacheControl, constants.NoStore)
		if !helpers.ValidRequest(r, path) {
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
		request, err := helpers.DecodeRequest[Request](w, r)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		result, err := run(r, request)
		helpers.WriteResult(w, result, err)
	})
}
