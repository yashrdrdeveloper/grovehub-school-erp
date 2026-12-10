package impl

import (
	"context"
	"time"

	"github.com/google/uuid"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/registration"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/constants"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func (strategy *Registration) Persist(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.accounts) || utils.IsNull(strategy.receipts) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	personID, err := uuid.Parse(flow.Person.GID)
	if err != nil || utils.IsEqual(personID, uuid.Nil) {
		return corepipeline.Fail[dto.CreateResult](registrationreceipt.ErrConflict)
	}
	accountID := uuid.NewString()
	eventID := uuid.NewString()
	registeredAt := time.Now().UTC()
	tenantID := flow.Actor.TenantID
	account := entity.Account{
		AccountID:     accountID,
		PersonGID:     personID.String(),
		TenantID:      &tenantID,
		Email:         flow.Request.Email,
		Status:        domainconstants.PendingSetup,
		Version:       1,
		SearchDetails: flow.Request.Email,
		CreatedAt:     registeredAt,
		UpdatedAt:     registeredAt,
	}
	if utils.IsNotEmpty(flow.Request.PhoneNumber) {
		account.Phone = &flow.Request.PhoneNumber
	}
	if err := strategy.accounts.Create(ctx, account); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	if err := strategy.receipts.Create(ctx, entity.RegistrationReceipt{
		TenantID: flow.Actor.TenantID, ActorID: flow.Actor.AccountID, IdempotencyKey: flow.Key,
		RequestSHA256: flow.Digest, AccountID: accountID, EventID: eventID, CreatedAt: registeredAt,
	}); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	if err := strategy.events.Enqueue(ctx, registration.Registration{
		TenantID: flow.Actor.TenantID, ActorID: flow.Actor.AccountID, AccountID: accountID,
		PersonGID: personID.String(), EventID: eventID, At: registeredAt,
	}); err != nil {
		return corepipeline.Fail[dto.CreateResult](err)
	}
	return corepipeline.Return(pendingResult(accountID, personID.String(), account.Email), true)
}

// A replay returns the creation receipt, not current lifecycle or mail state.
func pendingResult(accountID string, personID string, email string) dto.CreateResult {
	return dto.CreateResult{AccountID: accountID, PersonGID: personID, Email: email, Status: string(domainconstants.PendingSetup), Invitation: dto.InvitationStatus{Status: constants.AwaitingRoleAssignment}}
}
