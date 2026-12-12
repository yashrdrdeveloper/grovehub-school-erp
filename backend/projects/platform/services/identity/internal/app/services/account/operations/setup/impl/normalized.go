package impl

import (
	"context"
	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
	"time"

	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	dto "grovehub/services/identity/internal/app/dto/account"
	producer "grovehub/services/identity/internal/app/events/producers/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountrole"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	"grovehub/services/identity/internal/app/services/account/operations/setup/helpers"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/security/execution"
	executionconstants "grovehub/services/identity/internal/app/services/security/execution/constants"
)

type Normalized struct {
	accounts    repo.Reader
	writer      repo.SetupWriter
	tokens      tokens.Repository
	credentials credential.Service
	locker      authority.Locker
	readiness   approvalpolicy.Readiness
	assignments accountrole.Repository
	snapshots   authrepo.Repository
	events      producer.ChangedProducer
}

var _ setup.Operation = (*Normalized)(nil)

func NewNormalized(accounts repo.Reader, writer repo.SetupWriter, tokens tokens.Repository, credentials credential.Service, locker authority.Locker, readiness approvalpolicy.Readiness, assignments accountrole.Repository, snapshots authrepo.Repository, events producer.ChangedProducer) setup.Operation {
	return &Normalized{accounts: accounts, writer: writer, tokens: tokens, credentials: credentials, locker: locker, readiness: readiness, assignments: assignments, snapshots: snapshots, events: events}
}

func (operation *Normalized) Execute(ctx context.Context, grant string, input dto.Setup) (dto.SetupResult, error) {
	if utils.IsNull(ctx) || utils.IsNull(operation) || utils.IsNull(operation.accounts) || utils.IsNull(operation.writer) || utils.IsNull(operation.tokens) || utils.IsNull(operation.credentials) || utils.IsNull(operation.locker) || utils.IsNull(operation.readiness) || utils.IsNull(operation.events) || utils.IsNull(operation.assignments) || utils.IsNull(operation.snapshots) {
		return dto.SetupResult{}, authorization.ErrUnavailable
	}
	digest, proof, tenantID, err := helpers.AdmitProof(ctx, operation.accounts, operation.tokens, grant)
	if err != nil {
		return dto.SetupResult{}, err
	}
	if err := operation.tokens.ReserveSetupAttempt(ctx, digest, time.Now().UTC()); err != nil {
		return dto.SetupResult{}, err
	}
	var result dto.SetupResult
	err = operation.locker.Run(ctx, tenantID, func(tx context.Context) error {
		if err := operation.readiness.Require(tx, tenantID); err != nil {
			return err
		}
		current, err := operation.accounts.FindByID(tx, proof.AccountID)
		if err != nil {
			return err
		}
		if err := helpers.ValidateLockedAccount(tx, current, proof, tenantID); err != nil {
			return err
		}
		if err := eligibility.Require(tx, current, operation.assignments, operation.snapshots); err != nil {
			return err
		}
		id, err := operation.tokens.Consume(tx, digest, authenticationconstants.SetupGrant, time.Now().UTC())
		if err != nil {
			return err
		}
		if utils.IsNotEqual(id, current.AccountID) {
			return tokens.ErrInvalidToken
		}
		if err := operation.credentials.Set(tx, id, input.Password); err != nil {
			return err
		}
		if err := operation.writer.ActivateSetup(tx, tenantID, id, current.Version, time.Now().UTC()); err != nil {
			return err
		}
		after, err := operation.accounts.FindByID(tx, id)
		if err != nil {
			return err
		}
		if err := operation.tokens.Invalidate(tx, id, authenticationconstants.AccountSetup); err != nil {
			return err
		}
		if err := operation.tokens.Invalidate(tx, id, authenticationconstants.SetupGrant); err != nil {
			return err
		}
		eventCtx, err := execution.AccountOperation(tx, current.TenantID, executionconstants.AccountSetup)
		if err != nil {
			return err
		}
		if err := operation.events.Enqueue(eventCtx, domainconstants.ActivatedEvent, &current, &after); err != nil {
			return err
		}
		result = dto.SetupResult{AccountID: id, PersonGID: after.PersonGID, Status: string(after.Status), SetupCompleted: true}
		return nil
	})
	if err != nil {
		return dto.SetupResult{}, err
	}
	return result, nil
}
