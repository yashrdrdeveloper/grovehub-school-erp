package impl

import (
	"net/http"
	"strconv"
	"time"

	"grovehub/libs/core/utils"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/gateway/internal/src/constants"
	"grovehub/libs/platform/gateway/internal/src/contracts"
	"grovehub/libs/platform/gateway/internal/src/middleware/authentication"
	"grovehub/libs/platform/gateway/internal/src/middleware/csrf"
	"grovehub/libs/platform/gateway/internal/src/middleware/identityproof"
	"grovehub/libs/platform/gateway/internal/src/middleware/origin"
	"grovehub/libs/platform/gateway/internal/src/middleware/ratelimit"
	"grovehub/libs/platform/gateway/internal/src/middleware/workload"
	"grovehub/libs/platform/session"
)

func ValidConfiguredOrigin(value string) bool { return origin.ValidateConfigured(value) }

func Serve(writer http.ResponseWriter, request *http.Request, route platformbootstrap.Route, config contracts.Config, limits *ratelimit.Limiter) {
	request.Pattern = route.Method + " " + route.Pattern
	if route.Access == platformbootstrap.Restricted {
		writer.Header().Set("Cache-Control", "no-store")
	}
	if route.Access != platformbootstrap.Restricted && !origin.Valid(config.Origin, request) {
		http.Error(writer, constants.OriginRejected, http.StatusForbidden)
		return
	}
	if route.RateLimit > 0 {
		key := rateLimitKey(route)
		allowed, retry := limits.Allow(key+"\x00"+ratelimit.NormalizeRemoteAddress(request.RemoteAddr), route.RateLimit)
		if !allowed {
			seconds := int((retry + time.Second - 1) / time.Second)
			if seconds < 1 {
				seconds = 1
			}
			writer.Header().Set("Retry-After", strconv.Itoa(seconds))
			http.Error(writer, constants.RateLimitExceeded, http.StatusTooManyRequests)
			return
		}
	}

	ctx := request.Context()
	if route.Policy.RequireWorkload {
		verified, ok := workload.Verify(ctx, request, route.Policy, route.WorkloadVerifier)
		if !ok {
			http.Error(writer, constants.WorkloadRejected, http.StatusForbidden)
			return
		}
		ctx = verified
	}
	if route.Policy.RequireIdentityProof && !identityproof.Adapt(writer, request, route.Policy, ctx, route.IdentityProofAdapter) {
		return
	}
	if route.Access == platformbootstrap.Protected {
		if route.ExternalSessionVerifier != nil {
			if !authentication.VerifyExternalAccess(ctx, request, route.ExternalSessionVerifier) {
				http.Error(writer, constants.AuthenticationRequired, http.StatusUnauthorized)
				return
			}
		} else {
			principal, ok := authentication.Verify(ctx, config.Sessions, request)
			if !ok {
				http.Error(writer, constants.AuthenticationRequired, http.StatusUnauthorized)
				return
			}
			ctx = session.WithPrincipal(ctx, principal)
		}
	}
	if route.Policy.RequireCSRF && !csrf.Valid(request) {
		http.Error(writer, constants.CSRFRejected, http.StatusForbidden)
		return
	}
	if ctx.Err() != nil {
		http.Error(writer, constants.WorkloadRejected, http.StatusForbidden)
		return
	}
	if route.Policy.RequireAuthorization {
		if utils.IsNull(config.Authorize) || ctx.Err() != nil || config.Authorize.AuthorizeProtectedRoute(ctx, request.Pattern) != nil || ctx.Err() != nil {
			http.Error(writer, constants.AuthorizationDenied, http.StatusForbidden)
			return
		}
	}
	route.Handler.ServeHTTP(writer, request.WithContext(ctx))
}

func rateLimitKey(route platformbootstrap.Route) string {
	if route.RateLimitKey != "" {
		return route.RateLimitKey
	}
	return route.Method + " " + route.Pattern
}
