package provision

import (
	"context"
	"io"

	coredb "grovehub/libs/core/database"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	"grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	"grovehub/services/identity/internal/app/repository/accountrole"
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	receiptrepo "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
)

// Dependencies contains the transaction and entity-owned persistence boundaries for operator provisioning.
type Dependencies struct {
	UnitOfWork        coredb.UnitOfWork
	Locks             advisorylock.Locker
	Accounts          account.Repository
	Memberships       accountmembership.Repository
	AccountCounter    account.TenantCounter
	AssignmentCounter accountrole.TenantCounter
	Receipts          receiptrepo.Reader
	Credentials       credentialrepo.Repository
	Foundation        func() (foundationaccessor.Accessor, func(), error)
}

type DependenciesFactory func(context.Context) (Dependencies, func(), error)

// Operation provisions the first tenant administrator from the operator command.
type Operation interface {
	RunArgsWithDependencies(context.Context, []string, io.Reader, io.Writer, io.Writer, DependenciesFactory) error
}
