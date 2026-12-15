package authentication

import (
	"context"
	"net/http"

	"grovehub/libs/core/utils"
	"grovehub/libs/platform/session"
)

func Verify(ctx context.Context, verifier session.AccessVerifier, request *http.Request) (session.Principal, bool) {
	if ctx == nil || ctx.Err() != nil || utils.IsNull(verifier) || request == nil {
		return session.Principal{}, false
	}
	var secret string
	cookies := 0
	for _, cookie := range request.Cookies() {
		if cookie.Name == session.AccessCookie {
			cookies++
			secret = cookie.Value
		}
	}
	if cookies != 1 || secret == "" {
		return session.Principal{}, false
	}
	principal, err := verifier.VerifyAccess(ctx, secret)
	if err != nil || ctx.Err() != nil || principal.AccountID == "" || principal.SessionID == "" || principal.SessionGeneration < 1 {
		return session.Principal{}, false
	}
	return principal, true
}
