package impl

import (
	"context"
	"slices"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	receiptrepo "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/transactions/advisorylock"
)

type GlobalGuard struct {
	uow      coredatabase.UnitOfWork
	locks    advisorylock.Locker
	accounts accountrepo.TenantScopeReader
	receipts receiptrepo.Reader
	reader   authority.AdministratorReader
}

var _ authority.GlobalGuard = (*GlobalGuard)(nil)

func NewGlobalGuard(uow coredatabase.UnitOfWork, locks advisorylock.Locker, accounts accountrepo.TenantScopeReader, receipts receiptrepo.Reader, reader authority.AdministratorReader) authority.GlobalGuard {
	return &GlobalGuard{uow: uow, locks: locks, accounts: accounts, receipts: receipts, reader: reader}
}

func (guard *GlobalGuard) Run(ctx context.Context, operation func(context.Context) error) error {
	if utils.IsNull(ctx) || utils.IsNull(guard) || utils.IsNull(guard.uow) || utils.IsNull(guard.locks) || utils.IsNull(guard.accounts) || utils.IsNull(guard.receipts) || utils.IsNull(guard.reader) || utils.IsNull(operation) {
		return authority.ErrScopeRequired
	}
	// Never upgrade a shared global lock held by a tenant transaction.
	if coredatabase.TransactionActive(ctx) {
		return authority.ErrLockOrder
	}
	return guard.uow.Run(ctx, func(tx context.Context) error {
		if err := guard.locks.GlobalExclusive(tx); err != nil {
			return err
		}
		protected, err := guard.protectedTenants(tx)
		if err != nil {
			return err
		}
		if err := operation(tx); err != nil {
			return err
		}
		for _, tenantID := range protected {
			count, err := guard.reader.Count(tx, tenantID)
			if err != nil {
				return err
			}
			if count < 1 {
				return authority.ErrLastAdministrator
			}
		}
		return nil
	})
}

func (guard *GlobalGuard) protectedTenants(ctx context.Context) ([]string, error) {
	accounts, err := guard.accounts.TenantIDs(ctx)
	if err != nil {
		return nil, err
	}
	receipts, err := guard.receipts.TenantIDs(ctx)
	if err != nil {
		return nil, err
	}
	tenantIDs := append(accounts, receipts...)
	slices.Sort(tenantIDs)
	tenantIDs = slices.Compact(tenantIDs)
	protected := make([]string, 0, len(tenantIDs))
	for _, tenantID := range tenantIDs {
		count, err := guard.reader.Count(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		bootstrapped, err := guard.receipts.ExistsByTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if bootstrapped && count < 1 {
			return nil, authority.ErrBootstrapRequired
		}
		if count > 0 {
			protected = append(protected, tenantID)
		}
	}
	return protected, nil
}
