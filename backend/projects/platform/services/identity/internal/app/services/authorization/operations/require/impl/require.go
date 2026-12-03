package impl

import (
	"context"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	"grovehub/services/identity/internal/app/services/authorization/operations/require"
	"grovehub/services/identity/internal/app/services/authorization/operations/snapshot"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	loader snapshot.Loader
}

var _ require.Operation = (*Operation)(nil)

func New(loader snapshot.Loader) require.Operation {
	return &Operation{loader: loader}
}

func (operation *Operation) Execute(ctx context.Context, requested permission.Code) error {
	if utils.IsNull(ctx) {
		return principal.ErrAuthenticationRequired
	}

	if _, err := principal.RequireTenant(ctx); err != nil {
		return err
	}
	if !permission.IsDelegationCandidate(requested) {
		return authorization.ErrForbidden
	}
	if utils.IsNull(operation) || utils.IsNull(operation.loader) {
		return authorization.ErrUnavailable
	}

	snapshot, err := operation.loader.Load(ctx)
	if err != nil {
		return err
	}
	if !evaluate.Allowed(ctx, requested, snapshot) {
		return authorization.ErrForbidden
	}
	return nil
}
