package impl

import (
	"context"
	"strings"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
)

type Locker struct {
	uow   coredatabase.UnitOfWork
	locks advisorylock.Locker
}

var _ authority.Locker = (*Locker)(nil)

func New(uow coredatabase.UnitOfWork, locks advisorylock.Locker) authority.Locker {
	return &Locker{uow: uow, locks: locks}
}

func (locker *Locker) Run(ctx context.Context, tenantID string, operation func(context.Context) error) error {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) || utils.IsNull(ctx) || utils.IsNull(operation) {
		return authority.ErrScopeRequired
	}
	if utils.IsNull(locker) || utils.IsNull(locker.uow) || utils.IsNull(locker.locks) {
		return coredatabase.ErrMissingDatabase
	}
	return locker.uow.Run(ctx, func(tx context.Context) error {
		if err := locker.locks.GlobalShared(tx); err != nil {
			return err
		}
		if err := locker.locks.Tenant(tx, tenantID); err != nil {
			return err
		}
		return operation(tx)
	})
}
