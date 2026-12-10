package helpers

import (
	"context"
	"errors"
	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	accountrolerepo "grovehub/services/identity/internal/app/repository/accountrole"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	receiptrepo "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

// RequireUnprovisioned verifies the tenant and locks the manifest accounts.
// The caller must hold the global and provisioning locks.
func RequireUnprovisioned(ctx context.Context, m rbacprovision.Manifest, accounts accountrepo.ProvisioningLocker, assignments accountrolerepo.TenantCounter, roles rolerepo.TenantCounter, receipts receiptrepo.Reader) error {
	initialized, err := receipts.ExistsByTenant(ctx, m.TenantID)
	if err != nil {
		return err
	}
	assignmentCount, err := assignments.CountByTenant(ctx, m.TenantID)
	if err != nil {
		return err
	}
	roleCount, err := roles.CountByTenant(ctx, m.TenantID)
	if err != nil {
		return err
	}
	if initialized || assignmentCount != 0 || roleCount != 0 {
		return rbacprovision.ErrConflict
	}
	for _, a := range m.Administrators {
		version, err := accounts.LockProvisioningAccount(ctx, m.TenantID, a.AccountID)
		if errors.Is(err, accountrepo.ErrNotFound) {
			return rbacprovision.ErrConflict
		}
		if err != nil {
			return err
		}
		if utils.IsNotEqual(version, a.Version) {
			return rbacprovision.ErrConflict
		}
	}
	return nil
}
