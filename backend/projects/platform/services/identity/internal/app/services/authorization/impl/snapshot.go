package impl

import (
	"context"
	"errors"
	"fmt"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func (service *Service) load(ctx context.Context) (authorizationrepo.Snapshot, error) {
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return authorizationrepo.Snapshot{}, err
	}
	if service.repository == nil {
		return authorizationrepo.Snapshot{}, authorization.ErrUnavailable
	}
	snapshot, err := service.repository.LoadSnapshot(ctx, actor.TenantID, actor.AccountID)
	if errors.Is(err, authorizationrepo.ErrNotFound) {
		return authorizationrepo.Snapshot{}, authorization.ErrForbidden
	}
	if err != nil {
		return authorizationrepo.Snapshot{}, fmt.Errorf("%w: %w", authorization.ErrUnavailable, err)
	}
	if utils.IsNotEqual(snapshot.AccountID, actor.AccountID) || utils.IsNotEqual(snapshot.TenantID, actor.TenantID) || utils.IsNotEqual(snapshot.Status, entity.Active) {
		return authorizationrepo.Snapshot{}, authorization.ErrForbidden
	}
	return snapshot, nil
}
