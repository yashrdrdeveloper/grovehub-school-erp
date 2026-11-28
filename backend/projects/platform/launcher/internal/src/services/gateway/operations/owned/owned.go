package owned

import (
	"net/http"
	"strings"
)

// New dispatches only exact registered, service-authenticated restricted
// routes to their owner. A service must independently authenticate and
// authorize every handler it registers on owned. All other requests remain
// subject to the legacy gateway, including unknown routes.
func New(shared, owned *http.ServeMux, fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if shared == nil || owned == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		_, pattern := owned.Handler(r)
		method, path, exact := strings.Cut(pattern, " ")
		parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
		registered := exact && method == r.Method && strings.HasPrefix(path, "/") &&
			len(parts) >= 3 && parts[0] != "" && parts[1] == "restricted"

		if registered {
			_, sharedPattern := shared.Handler(r)
			if sharedPattern != pattern ||
				len(r.Header.Values("Cookie")) != 0 ||
				len(r.Header.Values("X-GH-Identity-Proof")) != 0 {
				w.WriteHeader(http.StatusForbidden)
				return
			}

			// ServeMux populates path values before invoking the owner's
			// controller. No request header can select a different owner.
			owned.ServeHTTP(w, r)
			return
		}

		if fallback == nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		fallback.ServeHTTP(w, r)
	})
}
