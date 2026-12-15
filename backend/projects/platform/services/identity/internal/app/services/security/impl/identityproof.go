package impl

import (
	"context"
	"net/http"
	"strings"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/constants/authentication"
)

func (module *RouteVerifier) AdaptIdentityProof(writer http.ResponseWriter, request *http.Request, policy platformbootstrap.RoutePolicy, ctx context.Context) bool {
	if ctx == nil || ctx.Err() != nil || policy.IdentityProofTarget == "" || request == nil {
		http.Error(writer, authentication.InvalidProofTargetMessage, http.StatusForbidden)
		return false
	}
	execution, ok := scope.From(ctx)
	if !ok || execution.Capability != policy.Capability || string(execution.Target.Level) != policy.TargetScope {
		http.Error(writer, authentication.RejectedProofScopeMessage, http.StatusForbidden)
		return false
	}
	values := request.Header.Values(authentication.IdentityProofHeader)
	if len(values) != 1 || values[0] == "" || len(values[0]) > authentication.MaximumIdentityProofBytes || strings.ContainsAny(values[0], " \t\r\n,;") {
		http.Error(writer, authentication.RejectedProofMessage, http.StatusForbidden)
		return false
	}
	kind, value, found := strings.Cut(policy.IdentityProofTarget, authentication.ProofTokenSeparator)
	if !found || value == "" {
		http.Error(writer, authentication.InvalidProofValueMessage, http.StatusForbidden)
		return false
	}
	proof := values[0]
	var cookieName string
	if kind == authentication.ProofTargetCookie {
		cookieName = map[string]string{authentication.ProofKindRefresh: session.RefreshCookie, authentication.ProofKindReset: session.ResetCookie, authentication.ProofKindSetup: session.SetupCookie}[value]
		if cookieName == "" {
			http.Error(writer, authentication.InvalidProofCookieMessage, http.StatusForbidden)
			return false
		}
	} else if kind == authentication.ProofTargetBearer {
		if value != authentication.ProofKindRecovery && value != authentication.ProofKindInvitation {
			http.Error(writer, authentication.InvalidProofSchemeMessage, http.StatusForbidden)
			return false
		}
	} else {
		http.Error(writer, authentication.InvalidProofValueMessage, http.StatusForbidden)
		return false
	}
	request.Header.Del(authentication.IdentityProofHeader)
	request.Header.Del(authentication.CookieHeader)
	request.Header.Del(authentication.AuthorizationHeader)
	if kind == authentication.ProofTargetCookie {
		request.AddCookie(&http.Cookie{Name: cookieName, Value: proof})
	} else {
		request.Header.Set(authentication.AuthorizationHeader, value+authentication.BearerSeparator+proof)
	}
	return true
}
