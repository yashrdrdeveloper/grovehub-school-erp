package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/effective"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	"grovehub/services/identity/internal/app/services/authorization/operations/snapshot"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	loader snapshot.Loader
}

var _ effective.Operation = (*Operation)(nil)

func New(loader snapshot.Loader) effective.Operation {
	return &Operation{loader: loader}
}

func (operation *Operation) Execute(ctx context.Context) ([]authconstants.PermissionCode, error) {
	if utils.IsNull(ctx) {
		return nil, principal.ErrAuthenticationRequired
	}
	if utils.IsNull(operation) || utils.IsNull(operation.loader) {
		return nil, authorization.ErrUnavailable
	}

	snapshot, err := operation.loader.Load(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]authconstants.PermissionCode, 0)
	for code := range snapshot.Permissions {
		if evaluate.Allowed(ctx, code, snapshot) {
			result = append(result, code)
		}
	}
	slices.Sort(result)
	return result, nil
}
