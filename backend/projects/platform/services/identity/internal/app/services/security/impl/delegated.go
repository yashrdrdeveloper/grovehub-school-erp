package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	security "grovehub/services/identity/internal/app/services/security"
)

func (verifier *Verifier) VerifyDelegatedSession(ctx context.Context, sessionID string) (platformsession.Principal, error) {
	if utils.IsNull(ctx) || utils.IsNull(verifier) || utils.IsNull(verifier.sessions) || utils.IsNull(verifier.accounts) {
		return platformsession.Principal{}, security.ErrVerifierUnavailable
	}
	if utils.IsEmpty(sessionID) {
		return platformsession.Principal{}, security.ErrDelegatedSession
	}
	session, err := verifier.sessions.FindDelegated(ctx, sessionID, time.Now().UTC())
	if err != nil {
		return platformsession.Principal{}, security.ErrInvalidSession
	}
	return verifier.principalForSession(ctx, session)
}
