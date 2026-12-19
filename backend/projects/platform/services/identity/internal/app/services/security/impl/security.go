package impl

import (
	"context"
	"time"

	"grovehub/libs/core/utils"
	platformsession "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountmembership "grovehub/services/identity/internal/app/repository/accountmembership"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	secrets "grovehub/services/identity/internal/app/services/authentication/helpers"
	security "grovehub/services/identity/internal/app/services/security"
)

// @Service
type Verifier struct {
	accounts    accountrepo.Repository
	memberships accountmembership.Repository
	tenantState platformsession.TenantStateLookup
	sessions    sessionrepo.AccessReader
	adminIDs    map[string]bool
}

var _ security.AccessVerifier = (*Verifier)(nil)

func New(accounts accountrepo.Repository, memberships accountmembership.Repository, tenantState platformsession.TenantStateLookup, sessions sessionrepo.AccessReader, adminIDs map[string]bool) security.AccessVerifier {
	return &Verifier{accounts: accounts, memberships: memberships, tenantState: tenantState, sessions: sessions, adminIDs: adminIDs}
}

func (verifier *Verifier) VerifyAccess(ctx context.Context, accessSecret string) (platformsession.Principal, error) {
	if utils.IsNull(ctx) || utils.IsNull(verifier) || utils.IsNull(verifier.sessions) || utils.IsNull(verifier.accounts) || utils.IsNull(verifier.memberships) || verifier.tenantState == nil {
		return platformsession.Principal{}, security.ErrVerifierUnavailable
	}
	hash, err := secrets.Digest(accessSecret, authconstants.AccessSecretBytes)
	if err != nil {
		return platformsession.Principal{}, security.ErrInvalidAccess
	}

	session, err := verifier.sessions.FindAccess(ctx, hash, time.Now().UTC())
	if err != nil {
		return platformsession.Principal{}, security.ErrInvalidSession
	}

	return verifier.principalForSession(ctx, session)
}
