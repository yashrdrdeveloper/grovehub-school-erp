package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/entity"
)

func (verifier *Verifier) VerifyDelegatedSession(ctx context.Context, sessionID string) (platformsession.Principal, error) {
	reader, ok := verifier.sessions.(interface {
		FindDelegated(context.Context, string, time.Time) (entity.Session, error)
	})
	if !ok || utils.IsEmpty(sessionID) {
		return platformsession.Principal{}, errors.New("delegated session unavailable")
	}
	session, err := reader.FindDelegated(ctx, sessionID, time.Now().UTC())
	if err != nil {
		return platformsession.Principal{}, errors.New("session is invalid")
	}
	return verifier.principalForSession(ctx, session)
}
