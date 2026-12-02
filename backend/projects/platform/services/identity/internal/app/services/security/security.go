package security

import (
	"context"

	platformsession "grovehub/libs/platform/session"
)

// AccessVerifier is the Identity-owned contract for validating a browser
// session. Launcher only depends on this interface, never SQL repositories.
type AccessVerifier interface {
	VerifyAccess(ctx context.Context, secret string) (platformsession.Principal, error)
	VerifyDelegatedSession(ctx context.Context, sessionID string) (platformsession.Principal, error)
}
