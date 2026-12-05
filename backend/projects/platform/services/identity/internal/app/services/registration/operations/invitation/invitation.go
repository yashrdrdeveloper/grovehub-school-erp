package invitation

import (
	"context"

	"grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/config"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	integrationclient "grovehub/services/integration/client/connection"
)

// WorkerRunner is the delivery contract consumed by runtime.
type WorkerRunner interface {
	RunOnce(ctx context.Context) (bool, error)
}

type WorkerDependencies struct {
	Repository  invitationrepo.Repository
	Accounts    accountrepo.Reader
	Tokens      tokenrepo.Repository
	Locker      authority.Locker
	Assignments accountrole.Repository
	Snapshots   authrepo.Repository
	Client      integrationclient.Client
	Config      config.Config
	TenantState session.TenantStateLookup
}
