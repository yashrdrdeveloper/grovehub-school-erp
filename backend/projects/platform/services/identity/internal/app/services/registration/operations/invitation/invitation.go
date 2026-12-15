package invitation

import (
	"context"
	"errors"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/platform/session"
	integrationclient "grovehub/services/identity/internal/app/accessor/integration"
	"grovehub/services/identity/internal/app/config"
	auditproducer "grovehub/services/identity/internal/app/events/producers/audit"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// Content is the encrypted rendering input used by the invitation delivery worker.
type Content struct {
	Title       string
	Name        string
	Description string
	Button      string
	URL         string
	Minutes     int
}

var (
	ErrDependenciesUnavailable    = errors.New("invitation dependencies unavailable")
	ErrEncryptionUnavailable      = errors.New("invitation encryption unavailable")
	ErrAccountScopeRequired       = errors.New("invitation requires a tenant-scoped account")
	ErrInvalidPurpose             = errors.New("invalid invitation purpose")
	ErrInvalidAccountState        = errors.New("invalid invitation account state")
	ErrInvalidTrustedURL          = errors.New("invalid trusted reset/setup URL")
	ErrWorkerUnavailable          = errors.New("invitation worker dependencies unavailable")
	ErrTenantStateUnavailable     = errors.New("tenant state resolver unavailable")
	ErrTenantOwnershipUnavailable = errors.New("tenant project ownership unavailable")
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
	Client      integrationclient.Accessor
	Config      config.Config
	TenantState session.TenantStateLookup
	Unit        coredatabase.UnitOfWork
	Audit       auditproducer.Producer
}
