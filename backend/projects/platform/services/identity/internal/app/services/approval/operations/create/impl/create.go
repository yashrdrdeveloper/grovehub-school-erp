package impl

import (
	"context"
	"errors"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/constants"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (operation *Operation) create(ctx context.Context, actor principal.Principal, requestType kind.RequestType, code permission.Code, reason string, key string, payload []byte, digest string, validate func(context.Context) error) (entity.ApprovalRequest, error) {
	var created entity.ApprovalRequest
	err := operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		if err := operation.authorizer.Require(tx, code); err != nil {
			return err
		}
		existing, err := operation.repository.FindByKey(tx, actor.TenantID, actor.AccountID, key)
		if err == nil {
			if utils.IsNotEqual(existing.RequestType, requestType) || utils.IsNotEqual(existing.PayloadSHA256, digest) || utils.IsNotEqual(existing.Reason, reason) {
				return repo.ErrConflict
			}
			if err := helpers.VerifyIntent(existing); err != nil {
				return err
			}
			created = existing
			return nil
		}
		if !errors.Is(err, repo.ErrNotFound) {
			return err
		}
		if err := validate(tx); err != nil {
			return err
		}
		policy, err := operation.repository.ActivePolicy(tx, actor.TenantID, requestType)
		if err != nil {
			return err
		}
		if err := helpers.ValidatePolicy(policy); err != nil {
			return err
		}
		now, err := operation.repository.Now(tx)
		if err != nil {
			return err
		}
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return err
		}
		created = entity.ApprovalRequest{RequestID: id, TenantID: actor.TenantID, PolicyID: policy.PolicyID, RequesterID: actor.AccountID, RequestType: requestType, Payload: payload, PayloadSHA256: digest, Reason: reason, IdempotencyKey: key, Status: kind.Pending, CurrentStep: 1, StepCount: len(policy.Steps), Version: 1, ExpiresAt: now.Add(constants.RequestLifetime), CreatedAt: now, UpdatedAt: now}
		return operation.repository.Insert(tx, created, policy.Steps)
	})
	if err != nil {
		return entity.ApprovalRequest{}, err
	}
	return created, nil
}
