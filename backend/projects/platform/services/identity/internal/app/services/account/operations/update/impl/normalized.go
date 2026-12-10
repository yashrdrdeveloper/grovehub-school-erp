package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"
	"time"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/events/producers/accountmetadata"
	mapper "grovehub/services/identity/internal/app/mappers/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/helpers"
	"grovehub/services/identity/internal/app/services/account/operations/update"
	updatehelpers "grovehub/services/identity/internal/app/services/account/operations/update/helpers"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
	routepolicyconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/account"
)

type Normalized struct {
	accounts    repo.Reader
	writer      repo.MetadataWriter
	assignments accountrole.Repository
	tokens      tokens.Repository
	locker      authority.Locker
	readiness   approvalpolicy.Readiness
	authorizer  authorization.Service
	mapper      mapper.Mapper
	validator   validator.Validator
	audit       accountmetadata.Recorder
	policy      routepolicy.Authorizer
	gate        routepolicy.ExecutionGate
}

var _ update.Operation = (*Normalized)(nil)

func NewNormalized(accounts repo.Reader, writer repo.MetadataWriter, assignments accountrole.Repository, tokens tokens.Repository, locker authority.Locker, readiness approvalpolicy.Readiness, authorizer authorization.Service, mapper mapper.Mapper, validator validator.Validator, audit accountmetadata.Recorder, policy routepolicy.Authorizer, gate routepolicy.ExecutionGate) update.Operation {
	return &Normalized{accounts: accounts, writer: writer, assignments: assignments, tokens: tokens, locker: locker, readiness: readiness, authorizer: authorizer, mapper: mapper, validator: validator, audit: audit, policy: policy, gate: gate}
}

func (operation *Normalized) Execute(ctx context.Context, accountID string, request dto.Update) (dto.Account, error) {
	if utils.IsNull(ctx) {
		return dto.Account{}, principal.ErrAuthenticationRequired
	}
	if utils.IsNull(operation) || utils.IsNull(operation.policy) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	if err := operation.policy.Authorize(ctx, routepolicyconstants.AccountUpdate); err != nil {
		return dto.Account{}, err
	}
	if utils.IsNull(operation.gate) {
		return dto.Account{}, authorization.ErrForbidden
	}
	if err := operation.gate.Require(ctx); err != nil {
		return dto.Account{}, err
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return dto.Account{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.accounts) || utils.IsNull(operation.writer) || utils.IsNull(operation.assignments) || utils.IsNull(operation.tokens) || utils.IsNull(operation.locker) || utils.IsNull(operation.readiness) || utils.IsNull(operation.authorizer) || utils.IsNull(operation.mapper) || utils.IsNull(operation.validator) || utils.IsNull(operation.audit) {
		return dto.Account{}, authorization.ErrUnavailable
	}
	id, username, err := updatehelpers.NormalizeRequest(accountID, request, operation.validator)
	if err != nil {
		return dto.Account{}, err
	}
	var result dto.Account
	err = operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		effective, err := operation.authorizer.Effective(tx)
		if err != nil {
			return err
		}
		if !slices.Contains(effective, authconstants.AccountUpdate) {
			return authorization.ErrForbidden
		}
		if err := operation.readiness.Require(tx, actor.TenantID); err != nil {
			return err
		}
		current, err := operation.accounts.FindByID(tx, id.String())
		if err != nil {
			return err
		}
		if utils.IsNull(current.TenantID) || utils.IsNotEqual(*current.TenantID, actor.TenantID) {
			return repo.ErrNotFound
		}
		if err := updatehelpers.RequireDelegation(tx, operation.assignments, actor.TenantID, current, effective); err != nil {
			return err
		}
		if utils.IsNotEqual(current.Version, *request.Version) {
			return repo.ErrVersionConflict
		}
		if utils.IsNotEqual(current.Status, domainconstants.Active) && utils.IsNotEqual(current.Status, domainconstants.PendingSetup) {
			return repo.ErrConflict
		}
		if utils.IsNotNull(current.Username) && utils.IsEqual(*current.Username, username) {
			result = operation.mapper.ToResponse(current)
			return nil
		}
		after := current
		after.Username = &username
		after.SearchDetails = helpers.SearchDetails(after)
		if err := operation.writer.UpdateMetadata(tx, repo.MetadataUpdate{TenantID: actor.TenantID, AccountID: current.AccountID, Version: current.Version, Status: current.Status, Username: username, SearchDetails: after.SearchDetails, UpdatedAt: time.Now().UTC()}); err != nil {
			return err
		}
		if utils.IsEqual(current.Status, domainconstants.PendingSetup) {
			for _, purpose := range []authenticationconstants.TokenPurpose{authenticationconstants.AccountSetup, authenticationconstants.SetupGrant} {
				if err := operation.tokens.Invalidate(tx, current.AccountID, purpose); err != nil {
					return err
				}
			}
		}
		after, err = operation.accounts.FindByID(tx, current.AccountID)
		if err != nil {
			return err
		}
		if err := operation.audit.Record(tx, current, after); err != nil {
			return err
		}
		result = operation.mapper.ToResponse(after)
		return nil
	})
	if err != nil {
		return dto.Account{}, err
	}
	return result, nil
}
