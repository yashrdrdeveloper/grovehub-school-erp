package impl

import (
	"errors"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

func NewActivation(client projectcatalog.Lifecycle) http.Handler {
	return lifecycleHandler(projectcatalog.ActivationPath, projectcatalog.ActivationCapability, client != nil,
		func(w http.ResponseWriter, r *http.Request) (any, error) {
			var request projectcatalog.ActivationRequest
			if err := corehttp.DecodeStrictJSON(r, &request); err != nil {
				return nil, projectcatalog.ErrInvalid
			}
			return client.Activate(r.Context(), request)
		})
}

func NewEntitlement(client projectcatalog.Lifecycle) http.Handler {
	return lifecycleHandler(projectcatalog.EntitlementPath, projectcatalog.EntitlementCapability, client != nil,
		func(w http.ResponseWriter, r *http.Request) (any, error) {
			var request projectcatalog.EntitlementRequest
			if err := corehttp.DecodeStrictJSON(r, &request); err != nil {
				return nil, projectcatalog.ErrInvalid
			}
			return client.SetEntitlement(r.Context(), request)
		})
}

func lifecycleHandler(path, capability string, available bool, run func(http.ResponseWriter, *http.Request) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodPost || r.URL.Path != path || r.URL.RawPath != "" || r.URL.RawQuery != "" || r.URL.ForceQuery {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if _, err := prepare.OwnerFor(r.Context(), capability); err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if !available {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 65536)
		result, err := run(w, r)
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
	})
}


func NewProvision(client projectcatalog.Provisioner) http.Handler {
	return lifecycleHandler(projectcatalog.ProvisionPath, projectcatalog.ProvisionCapability, client != nil,
		func(_ http.ResponseWriter, r *http.Request) (any, error) {
			var request projectcatalog.ProvisionRequest
			if err := corehttp.DecodeStrictJSON(r, &request); err != nil {
				return nil, projectcatalog.ErrInvalid
			}
			return client.Provision(r.Context(), request)
		})
}
