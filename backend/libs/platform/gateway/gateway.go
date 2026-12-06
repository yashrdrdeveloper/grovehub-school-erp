// Package gateway applies Platform route metadata without inspecting URL paths
// to infer security tiers. Service-owned bootstraps supply handlers and policy.
package gateway

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
)

type RouteAuthorizer interface {
	AuthorizeProtectedRoute(context.Context, string) error
}

type Config struct {
	Routes    platformbootstrap.Routes
	Sessions  session.AccessVerifier
	Authorize RouteAuthorizer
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
			ctx, ok = verifyWorkload(route.WorkloadVerifier, route.Policy, ctx, r)
			if !ok {
				http.Error(w, "workload authentication failed", http.StatusForbidden)
				return
			}
		}
		if route.Policy.RequireIdentityProof && (route.IdentityProofAdapter == nil || !route.IdentityProofAdapter(w, r, route.Policy, ctx)) {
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
		if route.Policy.RequireIdentityProof && (route.IdentityProofAdapter == nil || !route.IdentityProofAdapter(w, r, route.Policy, ctx)) {
			return
		}
		route.Handler.ServeHTTP(w, r.WithContext(ctx))
	case platformbootstrap.Restricted:
		ctx := r.Context()
		if route.Policy.RequireWorkload {
			verified, ok := verifyWorkload(route.WorkloadVerifier, route.Policy, ctx, r)
			if !ok {
				http.Error(w, "workload authentication failed", http.StatusForbidden)
				return
			}
			ctx = verified
		}
		if route.Policy.RequireIdentityProof && (route.IdentityProofAdapter == nil || !route.IdentityProofAdapter(w, r, route.Policy, ctx)) {
			return
		}
		route.Handler.ServeHTTP(w, r.WithContext(ctx))
	default:
		http.Error(w, "route policy is invalid", http.StatusForbidden)
	}
}

func verifyWorkload(verifier func(context.Context, *http.Request, platformbootstrap.RoutePolicy) (context.Context, error), policy platformbootstrap.RoutePolicy, ctx context.Context, r *http.Request) (context.Context, bool) {
	if verifier == nil {
		return nil, false
	}
	verified, err := verifier(ctx, r, policy)
	return verified, err == nil && verified != nil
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
