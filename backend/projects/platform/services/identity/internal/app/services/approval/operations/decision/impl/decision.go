package impl

import (
	"context"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/decision"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/approval/operations/transition"
	transitionimpl "grovehub/services/identity/internal/app/services/approval/operations/transition/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	repository repo.Repository
	transition transition.Runner
	snapshots  authrepo.Repository
}

var _ decision.Operation = (*Operation)(nil)

func New(repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository) decision.Operation {
	return &Operation{repository: repository, transition: transitionimpl.New(repository, locker), snapshots: snapshots}
}

func (operation *Operation) available() bool {
	return utils.IsNotNull(operation) && utils.IsNotNull(operation.repository) &&
		utils.IsNotNull(operation.transition) && utils.IsNotNull(operation.snapshots)
}

func (operation *Operation) Decide(ctx context.Context, request dto.Review) (entity.ApprovalRequest, error) {
	if utils.IsNull(ctx) {
		return entity.ApprovalRequest{}, principal.ErrAuthenticationRequired
	}
	_, err := principal.RequireTenant(ctx)
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	if !operation.available() {
		return entity.ApprovalRequest{}, authorization.ErrUnavailable
	}
	return operation.transition.Run(ctx, request.RequestID, func(tx context.Context, actor principal.Principal, current entity.ApprovalRequest) (entity.ApprovalRequest, error) {
		if err := helpers.ReviewerIndependent(current, actor.AccountID); err != nil {
			return entity.ApprovalRequest{}, err
		}
		step, err := operation.repository.Step(tx, actor.TenantID, current.RequestID, current.CurrentStep)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		if err := validate.Reviewer(tx, operation.snapshots, actor, step); err != nil {
			return entity.ApprovalRequest{}, err
		}
		if err := helpers.VerifyIntent(current); err != nil {
			return entity.ApprovalRequest{}, err
		}
		now, err := operation.repository.Now(tx)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		next, err := state.Decide(helpers.Snapshot(current), state.Actor{TenantID: actor.TenantID, AccountID: actor.AccountID}, request.Version, request.Decision, request.Comment, now)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		record := repo.ReviewRecord{RequesterID: current.RequesterID, ReviewerID: actor.AccountID, Decision: request.Decision, Comment: request.Comment, Step: current.CurrentStep, At: now}
		if err := operation.repository.InsertDecision(tx, actor.TenantID, current.RequestID, record); err != nil {
			return entity.ApprovalRequest{}, err
		}
		return helpers.Advance(current, next, now), nil
	})
}
