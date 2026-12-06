// Package gateway applies Platform route metadata without inspecting URL paths
// to infer security tiers. Service-owned bootstraps supply handlers and policy.
package gateway

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	coregateway "grovehub/libs/core/gateway"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
)

type RouteAuthorizer interface {
	AuthorizeProtectedRoute(context.Context, string) error
}

type Config struct {
	Routes    platformbootstrap.Routes
	Sessions  session.AccessVerifier
	Authorize RouteAuthorizer
	Workloads coregateway.WorkloadVerifier
	Origin    string
}

type Gateway struct {
	external *http.ServeMux
	internal *http.ServeMux
}

func New(config Config) (*Gateway, error) {
	if err := platformbootstrap.ValidateRoutes(config.Routes); err != nil {
		return nil, err
	}
	external := http.NewServeMux()
	internal := http.NewServeMux()
	for _, route := range config.Routes {
		pattern := route.Method + " " + route.Pattern
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			serveRoute(w, r, route, config)
		})
		switch route.Exposure {
		case platformbootstrap.External:
			external.Handle(pattern, handler)
		case platformbootstrap.Internal:
			internal.Handle(pattern, handler)
		}
	}
	return &Gateway{external: external, internal: internal}, nil
}

func (g *Gateway) External() http.Handler { return g.external }
func (g *Gateway) Internal() http.Handler { return g.internal }

// ServeHTTP dispatches by the route that actually matched. Internal routes are
// reachable through the private Platform listener and still pass workload and
// service-owned authorization before their handlers run.
func (g *Gateway) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if _, pattern := g.internal.Handler(request); pattern != "" {
		g.internal.ServeHTTP(writer, request)
		return
	}
	g.external.ServeHTTP(writer, request)
}

func serveRoute(w http.ResponseWriter, r *http.Request, route platformbootstrap.Route, config Config) {
	r.Pattern = r.Method + " " + route.Pattern
	if route.Access == platformbootstrap.Restricted {
		w.Header().Set("Cache-Control", "no-store")
	}
	if route.Access != platformbootstrap.Restricted && !validOrigin(config.Origin, r) {
		http.Error(w, "origin rejected", http.StatusForbidden)
		return
	}
	if route.RateLimit > 0 && !allow(route.Method+" "+route.Pattern, route.RateLimit, r) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	switch route.Access {
	case platformbootstrap.Public:
		ctx := r.Context()
		if route.Policy.RequireWorkload {
			var ok bool
			ctx, ok = verifyWorkload(config.Workloads, ctx, r)
			if !ok {
				http.Error(w, "workload authentication failed", http.StatusForbidden)
				return
			}
		}
		if route.Policy.RequireIdentityProof && !adaptIdentityProof(w, r, route, ctx) {
			return
		}
		if route.Policy.RequireCSRF && !validCSRF(r) {
			http.Error(w, "csrf rejected", http.StatusForbidden)
			return
		}
		route.Handler.ServeHTTP(w, r.WithContext(ctx))
	case platformbootstrap.Protected:
		principal, ok := authenticate(config.Sessions, r)
		if !ok {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		if route.Policy.RequireCSRF && !validCSRF(r) {
			http.Error(w, "csrf rejected", http.StatusForbidden)
			return
		}
		ctx := session.WithPrincipal(r.Context(), principal)
		if route.Policy.RequireAuthorization && (config.Authorize == nil || config.Authorize.AuthorizeProtectedRoute(ctx, r.Pattern) != nil) {
			http.Error(w, "authorization denied", http.StatusForbidden)
			return
		}
		if route.Policy.RequireIdentityProof && !adaptIdentityProof(w, r, route, ctx) {
			return
		}
		route.Handler.ServeHTTP(w, r.WithContext(ctx))
	case platformbootstrap.Restricted:
		ctx := r.Context()
		if route.Policy.RequireWorkload {
			verified, ok := verifyWorkload(config.Workloads, ctx, r)
			if !ok {
				http.Error(w, "workload authentication failed", http.StatusForbidden)
				return
			}
			ctx = verified
		}
		if route.Policy.RequireIdentityProof && !adaptIdentityProof(w, r, route, ctx) {
			return
		}
		route.Handler.ServeHTTP(w, r.WithContext(ctx))
	default:
		http.Error(w, "route policy is invalid", http.StatusForbidden)
	}
}

func verifyWorkload(verifier coregateway.WorkloadVerifier, ctx context.Context, r *http.Request) (context.Context, bool) {
	if verifier == nil {
		return nil, false
	}
	verified, err := verifier.VerifyWorkload(ctx, r)
	return verified, err == nil && verified != nil
}

func adaptIdentityProof(w http.ResponseWriter, r *http.Request, route platformbootstrap.Route, ctx context.Context) bool {
	if route.Policy.IdentityProofTarget == "" {
		http.Error(w, "identity proof target is not configured", http.StatusForbidden)
		return false
	}
	execution, ok := scope.From(ctx)
	if !ok || (route.Policy.Capability != "" && execution.Capability != route.Policy.Capability) {
		http.Error(w, "identity proof scope rejected", http.StatusForbidden)
		return false
	}
	if route.Policy.TargetScope != "" && string(execution.Target.Level) != route.Policy.TargetScope {
		http.Error(w, "identity proof target rejected", http.StatusForbidden)
		return false
	}
	values := r.Header.Values("X-GH-Identity-Proof")
	if len(values) != 1 || values[0] == "" || len(values[0]) > 2048 || strings.ContainsAny(values[0], " \t\r\n,;") {
		http.Error(w, "identity proof rejected", http.StatusForbidden)
		return false
	}
	kind, value, found := strings.Cut(route.Policy.IdentityProofTarget, ":")
	if !found || value == "" {
		http.Error(w, "identity proof target is invalid", http.StatusForbidden)
		return false
	}
	proof := values[0]
	r.Header.Del("X-GH-Identity-Proof")
	r.Header.Del("Cookie")
	r.Header.Del("Authorization")
	switch kind {
	case "COOKIE":
		cookieName := map[string]string{"Refresh": session.RefreshCookie, "Reset": session.ResetCookie, "Setup": session.SetupCookie}[value]
		if cookieName == "" {
			http.Error(w, "identity proof cookie is invalid", http.StatusForbidden)
			return false
		}
		r.AddCookie(&http.Cookie{Name: cookieName, Value: proof})
	case "BEARER":
		if value != "Recovery" && value != "Invitation" {
			http.Error(w, "identity proof scheme is invalid", http.StatusForbidden)
			return false
		}
		r.Header.Set("Authorization", value+" "+proof)
	default:
		http.Error(w, "identity proof target is invalid", http.StatusForbidden)
		return false
	}
	return true
}

func authenticate(verifier session.AccessVerifier, r *http.Request) (session.Principal, bool) {
	if verifier == nil {
		return session.Principal{}, false
	}
	cookie, err := r.Cookie(session.AccessCookie)
	if err != nil || cookie.Value == "" {
		return session.Principal{}, false
	}
	principal, err := verifier.VerifyAccess(r.Context(), cookie.Value)
	return principal, err == nil && principal.AccountID != ""
}

func validCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(session.CSRFName)
	if err != nil || cookie.Value == "" {
		return false
	}
	value := r.Header.Get("X-CSRF-Token")
	return value != "" && len(value) <= 256 && subtle.ConstantTimeCompare([]byte(value), []byte(cookie.Value)) == 1
}

func validOrigin(allowed string, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	origin := r.Header.Get("Origin")
	if allowed != "" && origin == allowed {
		return true
	}
	a, errA := url.Parse(allowed)
	b, errB := url.Parse(origin)
	if errA != nil || errB != nil || a.Scheme != "http" || b.Scheme != "http" || a.Port() == "" || a.Port() != b.Port() {
		return false
	}
	loopback := func(host string) bool { return host == "localhost" || host == "127.0.0.1" }
	return loopback(a.Hostname()) && loopback(b.Hostname())
}

type window struct {
	started time.Time
	count   int
}

var limits = struct {
	sync.Mutex
	entries map[string]window
}{entries: make(map[string]window)}

func allow(route string, limit int, r *http.Request) bool {
	key := route + "\x00" + r.RemoteAddr
	now := time.Now()
	limits.Lock()
	defer limits.Unlock()
	entry := limits.entries[key]
	if now.Sub(entry.started) >= time.Minute {
		entry = window{started: now}
	}
	if entry.count >= limit {
		limits.entries[key] = entry
		return false
	}
	entry.count++
	limits.entries[key] = entry
	return true
}

var ErrNoExternalRoute = errors.New("route is not externally exposed")
