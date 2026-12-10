package impl

import (
	"context"
	"strings"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/authorization/operations/protect"
)

type Guard struct {
	locker authority.Locker
	reader authority.AdministratorReader
}

var _ protect.Operation = (*Guard)(nil)

func New(locker authority.Locker, reader authority.AdministratorReader) protect.Operation {
	return &Guard{locker: locker, reader: reader}
}

// Run keeps the check and mutation under one tenant authority lock. A failed
// postcondition rolls back the mutation, provided the caller propagates errors.
func (guard *Guard) Run(ctx context.Context, tenantID string, operation func(context.Context) error) error {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) || utils.IsNull(ctx) || utils.IsNull(operation) {
		return authority.ErrScopeRequired
	}
	if utils.IsNull(guard) || utils.IsNull(guard.locker) || utils.IsNull(guard.reader) {
		return authorization.ErrUnavailable
	}
	return guard.locker.Run(ctx, tenantID, func(tx context.Context) error {
		before, err := guard.reader.Count(tx, tenantID)
		if err != nil {
			return err
		}
		if before < 1 {
			return authority.ErrBootstrapRequired
		}
		if err := operation(tx); err != nil {
			return err
		}
		after, err := guard.reader.Count(tx, tenantID)
		if err != nil {
			return err
		}
		if after < 1 {
			return authority.ErrLastAdministrator
		}
		return nil
	})
}
