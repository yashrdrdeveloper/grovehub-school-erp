package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	queries "grovehub/services/identity/internal/app/services/authorization/authority/constants/query"
)

type GlobalGuard struct {
	db     *gorm.DB
	reader authority.AdministratorReader
}

var _ authority.GlobalGuard = (*GlobalGuard)(nil)

func NewGlobalGuard(db *gorm.DB, reader authority.AdministratorReader) authority.GlobalGuard {
	return &GlobalGuard{db: db, reader: reader}
}

func (guard *GlobalGuard) Run(ctx context.Context, operation func(context.Context) error) error {
	if utils.IsNull(ctx) || utils.IsNull(guard) || utils.IsNull(guard.db) || utils.IsNull(guard.reader) || utils.IsNull(operation) {
		return authority.ErrScopeRequired
	}
	// Never upgrade a shared global lock held by a tenant transaction.
	if coredatabase.TransactionActive(ctx) {
		return authority.ErrLockOrder
	}
	return coredatabase.RunTransaction(ctx, guard.db, func(tx context.Context) error {
		db := coredatabase.TransactionDB(tx, guard.db)
		if err := db.Exec(queries.LockGlobalExclusive).Error; err != nil {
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
	db := coredatabase.TransactionDB(ctx, guard.db)
	var tenants []string
	if err := db.Raw(queries.Tenants).Scan(&tenants).Error; err != nil {
		return nil, err
	}
	protected := make([]string, 0, len(tenants))
	for _, tenantID := range tenants {
		count, err := guard.reader.Count(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		var bootstrapped bool
		if err := db.Raw(queries.Bootstrapped, tenantID).Scan(&bootstrapped).Error; err != nil {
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
