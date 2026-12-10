package impl

import (
	"context"

	"grovehub/libs/core/utils"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/visibility"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Runner struct {
	repository repo.Repository
	locker     authority.Locker
	snapshots  authrepo.Repository
}

var _ visibility.Runner = (*Runner)(nil)

func New(repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository) visibility.Runner {
	return &Runner{repository: repository, locker: locker, snapshots: snapshots}
}

func (runner *Runner) Run(ctx context.Context, operation func(context.Context, repo.Visibility) error) error {
	if utils.IsNull(ctx) {
		return principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if utils.IsNull(runner) || utils.IsNull(runner.repository) || utils.IsNull(runner.locker) || utils.IsNull(runner.snapshots) || utils.IsNull(operation) {
		return authorization.ErrUnavailable
	}
	return runner.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		snapshot, err := runner.snapshots.LoadSnapshot(tx, actor.TenantID, actor.AccountID)
		if err != nil {
			return err
		}
		grants, err := helpers.EligibleGrants(actor.AccountID, actor.TenantID, snapshot)
		if err != nil {
			return err
		}
		now, err := runner.repository.Now(tx)
		if err != nil {
			return err
		}
		return operation(tx, repo.Visibility{TenantID: actor.TenantID, AccountID: actor.AccountID, Grants: grants, Now: now})
	})
}
