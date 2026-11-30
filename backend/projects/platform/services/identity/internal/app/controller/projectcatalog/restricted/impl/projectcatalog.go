package impl

import (
	"errors"
	"net/http"

	corehttp "grovehub/libs/core/http"
	"grovehub/libs/platform/scope"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/services/projectcatalog/operations/prepare"
)

type controller struct {
	client projectcatalog.Client
}

func New(client projectcatalog.Client) http.Handler {
	return &controller{client: client}
}

func (c *controller) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost || r.URL.Path != projectcatalog.Path || r.URL.RawPath != "" ||
		r.URL.RawQuery != "" || r.URL.ForceQuery {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if _, err := prepare.Owner(r.Context()); err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if c.client == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	var request projectcatalog.Request
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	if err := corehttp.DecodeStrictJSON(r, &request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	result, err := c.client.Register(r.Context(), request)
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
