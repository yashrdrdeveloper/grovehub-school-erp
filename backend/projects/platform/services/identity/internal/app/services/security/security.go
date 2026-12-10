package security

import (
	"context"
	"errors"

	platformsession "grovehub/libs/platform/session"
)

var (
	ErrInvalidSession      = errors.New("session is invalid")
	ErrInvalidAccess       = errors.New("invalid access credential")
	ErrDelegatedSession    = errors.New("delegated session unavailable")
	ErrInactiveAccount     = errors.New("account is not active")
	ErrVerifierUnavailable = errors.New("access verifier unavailable")
)

// AccessVerifier is the Identity-owned contract for validating a browser
// session. Launcher only depends on this interface, never SQL repositories.
type AccessVerifier interface {
	VerifyAccess(ctx context.Context, secret string) (platformsession.Principal, error)
	VerifyDelegatedSession(ctx context.Context, sessionID string) (platformsession.Principal, error)
}
