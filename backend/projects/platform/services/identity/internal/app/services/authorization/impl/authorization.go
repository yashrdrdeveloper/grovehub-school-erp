package impl

import (
	"context"

	"grovehub/services/identity/internal/app/constants/permission"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/effective"
	effectiveimpl "grovehub/services/identity/internal/app/services/authorization/operations/effective/impl"
	"grovehub/services/identity/internal/app/services/authorization/operations/require"
	requireimpl "grovehub/services/identity/internal/app/services/authorization/operations/require/impl"
	snapshotimpl "grovehub/services/identity/internal/app/services/authorization/operations/snapshot/impl"
)

// @Service
type Service struct {
	require   require.Operation
	effective effective.Operation
}

var _ authorization.Service = (*Service)(nil)

func New(repository authorizationrepo.Repository) authorization.Service {
	loader := snapshotimpl.New(repository)
	return &Service{
		require:   requireimpl.New(loader),
		effective: effectiveimpl.New(loader),
	}
}

func (service *Service) Require(ctx context.Context, requested permission.Code) error {
	return service.require.Execute(ctx, requested)
}

func (service *Service) Effective(ctx context.Context) ([]permission.Code, error) {
	return service.effective.Execute(ctx)
}
