package impl

import (
	"context"
	"errors"
	"fmt"

	"grovehub/libs/core/utils"
	errorconstants "grovehub/services/identity/internal/app/constants/error"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/snapshot"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Loader struct {
	repository authorizationrepo.Repository
}

var _ snapshot.Loader = (*Loader)(nil)

func New(repository authorizationrepo.Repository) snapshot.Loader {
	return &Loader{repository: repository}
}

func (loader *Loader) Load(ctx context.Context) (authorizationrepo.Snapshot, error) {
	if utils.IsNull(ctx) {
		return authorizationrepo.Snapshot{}, principal.ErrAuthenticationRequired
	}

	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return authorizationrepo.Snapshot{}, err
	}
	if utils.IsNull(loader) || utils.IsNull(loader.repository) {
		return authorizationrepo.Snapshot{}, authorization.ErrUnavailable
	}
	snapshot, err := loader.repository.LoadSnapshot(ctx, actor.TenantID, actor.AccountID)
	if errors.Is(err, authorizationrepo.ErrNotFound) {
		return authorizationrepo.Snapshot{}, authorization.ErrForbidden
	}
	if err != nil {
		return authorizationrepo.Snapshot{}, fmt.Errorf(errorconstants.AuthorizationSnapshotUnavailableFormat, authorization.ErrUnavailable, err)
	}
	if !matchesActor(snapshot, actor) {
		return authorizationrepo.Snapshot{}, authorization.ErrForbidden
	}
	return snapshot, nil
}
