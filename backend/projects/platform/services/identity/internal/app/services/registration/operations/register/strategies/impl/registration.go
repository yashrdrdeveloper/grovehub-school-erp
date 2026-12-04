package impl

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	foundation "grovehub/services/foundation/client/person"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	producer "grovehub/services/identity/internal/app/events/producers/registration"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
	"grovehub/services/identity/internal/app/services/registration/operations/register/strategies"
)

// @Strategy
type Registration struct {
	writer     repo.RegistrationWriter
	foundation foundation.Client
	readiness  approvalpolicy.Readiness
	authorizer authorization.Service
	events     producer.Producer
}

var _ strategies.Registration = (*Registration)(nil)

func New(writer repo.RegistrationWriter, foundationClient foundation.Client, readiness approvalpolicy.Readiness, authorizer authorization.Service, events producer.Producer) strategies.Registration {
	return &Registration{writer: writer, foundation: foundationClient, readiness: readiness, authorizer: authorizer, events: events}
}

func (strategy *Registration) Authorize(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.authorizer) || utils.IsNull(strategy.readiness) || utils.IsNull(strategy.writer) || utils.IsNull(strategy.foundation) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	if err := strategy.authorizer.Require(ctx, permission.AccountCreate); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	if err := strategy.readiness.Require(ctx, flow.Actor.TenantID); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Next[dto.CreateResult]()
}

func (strategy *Registration) Idempotency(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.writer) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	receipt, err := strategy.writer.FindRegistration(ctx, flow.Actor.TenantID, flow.Actor.AccountID, flow.Key)
	if err == nil {
		if utils.IsNotEqual(receipt.Digest, flow.Digest) {
			return corepipeline.Fail[dto.CreateResult](repo.ErrConflict)
		}
		return corepipeline.Return(pendingResult(receipt.AccountID, receipt.PersonGID, receipt.Email), false)
	}
	if !errors.Is(err, repo.ErrNotFound) {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Next[dto.CreateResult]()
}

func (strategy *Registration) ResolvePerson(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.foundation) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	if err := resolvePerson(ctx, strategy.foundation, flow); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Next[dto.CreateResult]()
}

func (strategy *Registration) Persist(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.writer) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	personID, err := uuid.Parse(flow.Person.GID)
	if err != nil || personID == uuid.Nil {
		return corepipeline.Fail[dto.CreateResult](repo.ErrConflict)
	}
	registration := repo.Registration{
		TenantID:  flow.Actor.TenantID,
		ActorID:   flow.Actor.AccountID,
		AccountID: uuid.NewString(),
		PersonGID: personID.String(),
		Email:     flow.Request.Email,
		Key:       flow.Key,
		Digest:    flow.Digest,
		EventID:   uuid.NewString(),
		At:        time.Now().UTC(),
	}
	if utils.IsNotEmpty(flow.Request.PhoneNumber) {
		registration.Phone = &flow.Request.PhoneNumber
	}
	if err := strategy.writer.CreatePending(ctx, registration); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	if err := strategy.events.Enqueue(ctx, registration); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Return(pendingResult(registration.AccountID, registration.PersonGID, registration.Email), true)
}

// A replay returns the creation receipt, not current lifecycle or mail state.
func pendingResult(accountID string, personID string, email string) dto.CreateResult {
	return dto.CreateResult{AccountID: accountID, PersonGID: personID, Email: email, Status: string(entity.PendingSetup), Invitation: dto.InvitationStatus{Status: "AWAITING_ROLE_ASSIGNMENT"}}
}
