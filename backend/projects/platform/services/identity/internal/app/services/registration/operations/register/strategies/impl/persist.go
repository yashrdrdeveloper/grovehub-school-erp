package impl

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"time"

	"github.com/google/uuid"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/account"
	repo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register/constants"
	"grovehub/services/identity/internal/app/services/registration/operations/register/flows"
)

func (strategy *Registration) Persist(ctx context.Context, flow *flows.Register) corepipeline.Outcome[dto.CreateResult] {
	if utils.IsNull(ctx) || utils.IsNull(strategy) || utils.IsNull(flow) || utils.IsNull(strategy.writer) || utils.IsNull(strategy.events) {
		return corepipeline.Fail[dto.CreateResult](authorization.ErrUnavailable)
	}
	personID, err := uuid.Parse(flow.Person.GID)
	if err != nil || utils.IsEqual(personID, uuid.Nil) {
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
	return dto.CreateResult{AccountID: accountID, PersonGID: personID, Email: email, Status: string(domainconstants.PendingSetup), Invitation: dto.InvitationStatus{Status: constants.AwaitingRoleAssignment}}
}
