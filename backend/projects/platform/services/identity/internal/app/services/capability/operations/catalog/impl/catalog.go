package impl

import (
	"context"
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/capability"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/capability/helpers"
	"grovehub/services/identity/internal/app/services/capability/operations/catalog"
	repo "grovehub/services/identity/internal/app/services/capability/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type Operation struct {
	reader     repo.Reader
	locker     authority.Locker
	authorizer authorization.Service
}

var _ catalog.Operation = (*Operation)(nil)

func New(reader repo.Reader, locker authority.Locker, authorizer authorization.Service) catalog.Operation {
	return &Operation{reader: reader, locker: locker, authorizer: authorizer}
}

func (operation *Operation) Execute(ctx context.Context) (dto.Catalog, error) {
	if utils.IsNull(ctx) {
		return dto.Catalog{}, principal.ErrAuthenticationRequired
	}
	actor, err := principal.RequireTenant(ctx)
	if err != nil {
		return dto.Catalog{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.reader) || utils.IsNull(operation.locker) || utils.IsNull(operation.authorizer) {
		return dto.Catalog{}, authorization.ErrUnavailable
	}
	var result dto.Catalog
	err = operation.locker.Run(ctx, actor.TenantID, func(tx context.Context) error {
		effective, err := operation.authorizer.Effective(tx)
		if err != nil {
			return err
		}
		if !slices.Contains(effective, authconstants.PermissionView) {
			return authorization.ErrForbidden
		}
		rows, err := operation.reader.Available(tx, actor.TenantID)
		if err != nil {
			return err
		}
		result = helpers.Catalog(rows, effective)
		return nil
	})
	if err != nil {
		return dto.Catalog{}, err
	}
	return result, nil
}
