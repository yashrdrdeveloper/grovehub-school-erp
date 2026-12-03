package impl

import (
	"context"

	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	mapperimpl "grovehub/services/identity/internal/app/mappers/approval/impl"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	reader     repo.Reader
	repository repo.Repository
	locker     authority.Locker
	snapshots  authrepo.Repository
	mapper     approvalmapper.Mapper
}

var _ approval.Reader = (*Operation)(nil)

func New(reader repo.Reader, repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository) approval.Reader {
	return &Operation{reader: reader, repository: repository, locker: locker, snapshots: snapshots, mapper: mapperimpl.New()}
}

func (service *Operation) read(ctx context.Context, operation func(context.Context, repo.Visibility) error) error {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return err
	}
	if service.reader == nil || service.repository == nil || service.locker == nil || service.snapshots == nil {
		return authorization.ErrUnavailable
	}
	return service.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		snapshot, err := service.snapshots.LoadSnapshot(tx, actor.TenantID, actor.AccountID)
		if err != nil {
			return err
		}
		grants, err := helpers.EligibleGrants(actor.AccountID, actor.TenantID, snapshot)
		if err != nil {
			return err
		}
		now, err := service.repository.Now(tx)
		if err != nil {
			return err
		}
		return operation(tx, repo.Visibility{TenantID: actor.TenantID, AccountID: actor.AccountID, Grants: grants, Now: now})
	})
}
