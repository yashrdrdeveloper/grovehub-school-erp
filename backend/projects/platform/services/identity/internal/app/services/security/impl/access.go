package impl

import (
	"context"
	"errors"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	security "grovehub/services/identity/internal/app/services/security"
)

type Verifier struct {
	accounts accountrepo.Repository
	sessions sessionrepo.AccessReader
	adminIDs map[string]bool
}

var _ security.AccessVerifier = (*Verifier)(nil)

func New(accounts accountrepo.Repository, sessions sessionrepo.AccessReader, adminIDs map[string]bool) security.AccessVerifier {
	return &Verifier{accounts: accounts, sessions: sessions, adminIDs: adminIDs}
}

func (verifier *Verifier) VerifyAccess(ctx context.Context, accessSecret string) (platformsession.Principal, error) {
	if utils.IsNull(verifier.sessions) {
		return platformsession.Principal{}, errors.New("session is invalid")
	}
	hash, err := secrets.Digest(accessSecret, authconstants.AccessSecretBytes)
	if err != nil {
		return platformsession.Principal{}, errors.New("invalid access credential")
	}

	session, err := verifier.sessions.FindAccess(ctx, hash, time.Now().UTC())
	if err != nil {
		return platformsession.Principal{}, errors.New("session is invalid")
	}

	return verifier.principalForSession(ctx, session)
}
