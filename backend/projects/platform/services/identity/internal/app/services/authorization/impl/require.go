package impl

import (
	"context"

	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (service *Service) Require(ctx context.Context, requested permission.Code) error {
	if _, err := principal.RequireTenant(ctx); err != nil {
		return err
	}
	if !permission.IsDelegationCandidate(requested) {
		return authorization.ErrForbidden
	}
	snapshot, err := service.load(ctx)
	if err != nil {
		return err
	}
	if !evaluate.Allowed(ctx, requested, snapshot) {
		return authorization.ErrForbidden
	}
	return nil
}
