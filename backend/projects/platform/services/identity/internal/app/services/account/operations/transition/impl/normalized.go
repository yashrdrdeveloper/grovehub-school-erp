package impl

import (
	"context"
	"slices"
	"time"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	accountdto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	accountproducer "grovehub/services/identity/internal/app/events/producers/account"
	accountmapper "grovehub/services/identity/internal/app/mappers/account"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/repository/authority"
	sessionrepo "grovehub/services/identity/internal/app/repository/session"
	"grovehub/services/identity/internal/app/services/account/helpers"
	"grovehub/services/identity/internal/app/services/account/operations/transition"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Normalized struct {
	guard       authority.Guard
	readiness   approvalpolicy.Readiness
	authorizer  authorization.Service
	accounts    accountrepo.Reader
	writer      accountrepo.StatusWriter
	assignments accountrole.Repository
	sessions    sessionrepo.Repository
	mapper      accountmapper.Mapper
	events      accountproducer.ChangedProducer
}

var _ transition.Operation = (*Normalized)(nil)

// NewNormalized constructs the internal account lifecycle effect. The approval
// executor must bind this operation to the reviewed request and independent decision.
func NewNormalized(guard authority.Guard, readiness approvalpolicy.Readiness, authorizer authorization.Service, accounts accountrepo.Reader, writer accountrepo.StatusWriter, assignments accountrole.Repository, sessions sessionrepo.Repository, mapper accountmapper.Mapper, events accountproducer.ChangedProducer) transition.Operation {
	return &Normalized{guard: guard, readiness: readiness, authorizer: authorizer, accounts: accounts, writer: writer, assignments: assignments, sessions: sessions, mapper: mapper, events: events}
}

func (operation *Normalized) Execute(ctx context.Context, request transition.Request) (accountdto.Account, error) {
	if utils.IsNull(ctx) {
		return accountdto.Account{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return accountdto.Account{}, err
	}
	code, known := transitionPermission(request.Action)
	if !known || request.Version < 1 {
		return accountdto.Account{}, accountrepo.ErrConflict
	}
	if utils.IsNull(operation) || utils.IsNull(operation.guard) || utils.IsNull(operation.readiness) || utils.IsNull(operation.authorizer) || utils.IsNull(operation.accounts) || utils.IsNull(operation.writer) || utils.IsNull(operation.assignments) || utils.IsNull(operation.sessions) || utils.IsNull(operation.mapper) || utils.IsNull(operation.events) {
		return accountdto.Account{}, authorization.ErrUnavailable
	}
	var updated accountdto.Account
	err = operation.guard.Run(ctx, actor.TenantID, func(tx context.Context) error {
		if err := operation.readiness.Require(tx, actor.TenantID); err != nil {
			return err
		}
		effective, err := operation.authorizer.Effective(tx)
		if err != nil {
			return err
		}
		if !slices.Contains(effective, code) {
			return authorization.ErrForbidden
		}
		current, err := operation.accounts.FindByID(tx, request.AccountID)
		if err != nil {
			return err
		}
		if utils.IsNull(current.TenantID) || utils.IsNotEqual(*current.TenantID, actor.TenantID) {
			return accountrepo.ErrNotFound
		}
		if utils.IsNotEqual(current.Version, request.Version) {
			return accountrepo.ErrVersionConflict
		}
		next, err := helpers.NextStatus(current.Status, request.Action)
		if err != nil {
			return err
		}
		if err := operation.checkRoles(tx, actor.TenantID, current, next, effective); err != nil {
			return err
		}
		if err := operation.writer.ChangeStatus(tx, accountrepo.StatusChange{TenantID: actor.TenantID, AccountID: current.AccountID, Version: current.Version, Before: current.Status, After: next, UpdatedAt: time.Now().UTC()}); err != nil {
			return err
		}
		if utils.IsEqual(next, entity.Suspended) || utils.IsEqual(next, entity.Deactivated) {
			if _, err := operation.sessions.RevokeAll(tx, current.AccountID); err != nil {
				return err
			}
		}
		after, err := operation.accounts.FindByID(tx, current.AccountID)
		if err != nil {
			return err
		}
		if err := operation.events.Enqueue(tx, eventOperation(next), &current, &after); err != nil {
			return err
		}
		updated = operation.mapper.ToResponse(after)
		return nil
	})
	if err != nil {
		return accountdto.Account{}, err
	}
	return updated, nil
}
