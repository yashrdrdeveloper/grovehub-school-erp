package impl

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/events/producers/registration"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/accountmembership"
	"grovehub/services/identity/internal/app/repository/registrationreceipt"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/constants"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func (strategy *Registration) Persist(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.accounts) || utils.IsNull(strategy.memberships) || utils.IsNull(strategy.receipts) || utils.IsNull(strategy.events) {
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
	existingAccount, findErr := strategy.accounts.FindByPersonGID(ctx, personID.String())
	newAccount := findErr != nil
	if findErr != nil && !errors.Is(findErr, accountrepo.ErrNotFound) {
		return corepipeline.Fail[dto.CreateResult](findErr)
	}
	if !newAccount {
		if !strings.EqualFold(existingAccount.Email, flow.Request.Email) {
			return corepipeline.Fail[dto.CreateResult](registrationreceipt.ErrConflict)
		}
		accountID = existingAccount.AccountID
		membership, membershipErr := strategy.memberships.Find(ctx, tenantID, accountID)
		if membershipErr == nil {
			return corepipeline.Fail[dto.CreateResult](registrationreceipt.ErrConflict)
		}
		if errors.Is(membershipErr, accountmembership.ErrNotFound) {
			membership = entity.AccountMembership{
				AccountID: accountID, TenantID: tenantID, Status: string(existingAccount.Status),
				Version: 1, CreatedAt: registeredAt, UpdatedAt: registeredAt,
			}
			if err := strategy.memberships.Create(ctx, membership); err != nil {
				return corepipeline.Fail[dto.CreateResult](err)
			}
		} else if membershipErr != nil {
			return corepipeline.Fail[dto.CreateResult](membershipErr)
		}
		if err := strategy.receipts.Create(ctx, entity.RegistrationReceipt{
			TenantID: tenantID, ActorID: flow.Actor.AccountID, IdempotencyKey: flow.Key,
			RequestSHA256: flow.Digest, AccountID: accountID, EventID: eventID, CreatedAt: registeredAt,
		}); err != nil {
			return corepipeline.Fail[dto.CreateResult](err)
		}
		if err := strategy.events.Enqueue(ctx, registration.Registration{
			TenantID: tenantID, ActorID: flow.Actor.AccountID, AccountID: accountID,
			PersonGID: personID.String(), EventID: eventID, At: registeredAt,
		}); err != nil {
			return corepipeline.Fail[dto.CreateResult](err)
		}
		return corepipeline.Return(dto.CreateResult{
			AccountID: accountID, PersonGID: personID.String(), Email: existingAccount.Email,
			Status: string(membership.Status), Invitation: dto.InvitationStatus{Status: constants.AwaitingRoleAssignment},
		}, true)
	}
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
	if err := strategy.memberships.Create(ctx, entity.AccountMembership{
		AccountID: accountID, TenantID: tenantID, Status: string(domainconstants.PendingSetup),
		Version: 1, CreatedAt: registeredAt, UpdatedAt: registeredAt,
	}); err != nil {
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
