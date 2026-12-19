package bootstrapadmin

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"gorm.io/gorm"

	coredb "grovehub/libs/core/database"
	"grovehub/libs/platform/command"
	foundationaccessor "grovehub/services/identity/internal/app/accessor/foundation"
	accountimpl "grovehub/services/identity/internal/app/repository/account/impl"
	accountmembershipimpl "grovehub/services/identity/internal/app/repository/accountmembership/impl"
	accountroleimpl "grovehub/services/identity/internal/app/repository/accountrole/impl"
	credentialimpl "grovehub/services/identity/internal/app/repository/passwordcredential/impl"
	receiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	adminservice "grovehub/services/identity/internal/app/services/bootstrapadmin"
	"grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision"
	adminconstants "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision/constants"
	advisorylockimpl "grovehub/services/identity/internal/app/transactions/advisorylock/impl"
)

type Runner func(context.Context, []string, io.Reader, io.Writer, io.Writer) error

type FoundationClientFactory func(context.Context) (foundationaccessor.Accessor, func(), error)

// @Strategy
type strategy struct {
	run Runner
}

func New(database command.Database[*gorm.DB], factory FoundationClientFactory, service adminservice.Service) command.Command {
	return NewWithRunner(func(ctx context.Context, args []string, input io.Reader, output, diagnostics io.Writer) error {
		return service.RunArgsWithDependencies(ctx, args, input, output, diagnostics, func(ctx context.Context) (provision.Dependencies, func(), error) {
			if database == nil {
				return provision.Dependencies{}, nil, coredb.ErrMissingDatabase
			}
			db, closeDB, err := database.Business(ctx)
			if err != nil {
				return provision.Dependencies{}, closeDB, err
			}
			dependencies := provision.Dependencies{
				UnitOfWork:        coredb.NewUnitOfWork(db),
				Locks:             advisorylockimpl.New(db),
				Accounts:          accountimpl.New(db),
				Memberships:       accountmembershipimpl.New(db),
				AccountCounter:    accountimpl.NewTenantCounter(db),
				AssignmentCounter: accountroleimpl.NewTenantCounter(db),
				Receipts:          receiptimpl.NewReader(db),
				Credentials:       credentialimpl.New(db),
			}
			if factory != nil {
				dependencies.Foundation = func() (foundationaccessor.Accessor, func(), error) {
					return factory(ctx)
				}
			}
			return dependencies, closeDB, nil
		})
	})
}

func NewWithRunner(run Runner) command.Command {
	return &strategy{run: run}
}

func (s *strategy) Run(ctx context.Context, args []string, output, diagnostics io.Writer) int {
	if s.run == nil {
		_, _ = fmt.Fprintln(diagnostics, adminconstants.RunnerRequiredMessage)
		return 1
	}
	if err := s.run(ctx, args, os.Stdin, output, diagnostics); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		_, _ = fmt.Fprintln(diagnostics, adminconstants.DiagnosticPrefix, err)
		return 1
	}
	return 0
}
