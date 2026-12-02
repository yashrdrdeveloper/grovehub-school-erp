package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
)

func (verifier *Verifier) VerifyDelegatedSession(ctx context.Context, sessionID string) (platformsession.Principal, error) {
	if utils.IsNull(verifier.sessions) || utils.IsEmpty(sessionID) {
		return platformsession.Principal{}, errors.New("delegated session unavailable")
	}
	session, err := verifier.sessions.FindDelegated(ctx, sessionID, time.Now().UTC())
	if err != nil {
		return platformsession.Principal{}, errors.New("session is invalid")
	}
	return verifier.principalForSession(ctx, session)
}
