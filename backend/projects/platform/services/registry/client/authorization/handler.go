package authorization

import (
	"context"
	"net/http"
	"strings"
)

// TokenSource signs a credential for the exact outgoing method and URI.
// Its implementation belongs to the calling workload, not Registry.
type TokenSource func(ctx context.Context, method, requestURI string) (string, error)

// AuthenticatedHandler attaches a fresh workload credential to each generated
// client call. The destination still independently verifies every credential.
// No incoming browser or actor credentials are propagated.
func AuthenticatedHandler(destination http.Handler, source TokenSource) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if destination == nil || source == nil || r.URL == nil || r.Context().Err() != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		token, err := source(r.Context(), r.Method, r.URL.RequestURI())
		if err != nil || token == "" || strings.ContainsAny(token, " \t\r\n,") {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		out := r.Clone(r.Context())
		out.Header = make(http.Header)
		for _, name := range []string{"Accept", "Content-Type", "Idempotency-Key", "Traceparent", "Tracestate", "X-Correlation-ID", "X-Request-ID"} {
			for _, value := range r.Header.Values(name) {
				out.Header.Add(name, value)
			}
		}
		out.Header.Set("Authorization", "Bearer "+token)
		destination.ServeHTTP(w, out)
	})
}
