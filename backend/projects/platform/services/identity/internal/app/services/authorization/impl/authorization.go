package impl

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/effective"
	"grovehub/services/identity/internal/app/services/authorization/operations/require"
)

// @Service
type Service struct {
	require   require.Operation
	effective effective.Operation
}

var _ authorization.Service = (*Service)(nil)

func New(requireOperation require.Operation, effectiveOperation effective.Operation) authorization.Service {
	return &Service{
		require:   requireOperation,
		effective: effectiveOperation,
	}
}

func (service *Service) Require(ctx context.Context, requested authconstants.PermissionCode) error {
	if utils.IsNull(service) || utils.IsNull(service.require) {
		return authorization.ErrUnavailable
	}
	return service.require.Execute(ctx, requested)
}

func (service *Service) Effective(ctx context.Context) ([]authconstants.PermissionCode, error) {
	if utils.IsNull(service) || utils.IsNull(service.effective) {
		return nil, authorization.ErrUnavailable
	}
	return service.effective.Execute(ctx)
}
