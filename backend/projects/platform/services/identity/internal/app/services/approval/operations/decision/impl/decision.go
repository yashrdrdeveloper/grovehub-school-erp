package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/decision"
	"grovehub/services/identity/internal/app/services/approval/operations/state"
	"grovehub/services/identity/internal/app/services/approval/operations/transition"
	"grovehub/services/identity/internal/app/services/approval/operations/validate"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
	validator "grovehub/services/identity/internal/app/validators/approval"
)

type Operation struct {
	repository repo.Repository
	transition transition.Runner
	snapshots  authrepo.Repository
	validator  validator.Validator
}

var _ decision.Operation = (*Operation)(nil)

func New(repository repo.Repository, runner transition.Runner, snapshots authrepo.Repository, validation validator.Validator) decision.Operation {
	return &Operation{repository: repository, transition: runner, snapshots: snapshots, validator: validation}
}

func (operation *Operation) available() bool {
	return utils.IsNotNull(operation) && utils.IsNotNull(operation.repository) &&
		utils.IsNotNull(operation.transition) && utils.IsNotNull(operation.snapshots) && utils.IsNotNull(operation.validator)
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
		if err := validate.ReviewAdmission(tx, operation.repository, operation.snapshots, actor, current); err != nil {
			return entity.ApprovalRequest{}, err
		}
		validated, err := coreannotation.Process(request, operation.validator.DecisionRules())
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		now, err := operation.repository.Now(tx)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		next, err := state.Decide(helpers.Snapshot(current), state.Actor{TenantID: actor.TenantID, AccountID: actor.AccountID}, validated.Version, validated.Decision, validated.Comment, now)
		if err != nil {
			return entity.ApprovalRequest{}, err
		}
		record := repo.ReviewRecord{RequesterID: current.RequesterID, ReviewerID: actor.AccountID, Decision: validated.Decision, Comment: validated.Comment, Step: current.CurrentStep, At: now}
		if err := operation.repository.InsertDecision(tx, actor.TenantID, current.RequestID, record); err != nil {
			return entity.ApprovalRequest{}, err
		}
		return helpers.Advance(current, next, now), nil
	})
}
