package impl

import (
	"context"
	"encoding/json"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	queries "grovehub/services/identity/internal/app/services/approvalpolicy/operations/provision/constants/query"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/rbacprovision"
)

type Readiness struct {
	db             *gorm.DB
	locker         authority.Locker
	provisioning   rbacprovision.Readiness
	administrators authority.AdministratorReader
}

var _ approvalpolicy.Readiness = (*Readiness)(nil)

// NewReadiness composes tenant provisioning and live approval policy checks.
// Per-effect permission and version checks remain independently required.
func NewReadiness(db *gorm.DB, locker authority.Locker, provisioning rbacprovision.Readiness, administrators authority.AdministratorReader) approvalpolicy.Readiness {
	return &Readiness{db: db, locker: locker, provisioning: provisioning, administrators: administrators}
}

func (reader *Readiness) Require(ctx context.Context, tenantID string) error {
	if utils.IsNull(ctx) || utils.IsNull(reader) || utils.IsNull(reader.db) {
		return coredatabase.ErrMissingDatabase
	}
	if utils.IsNull(reader.locker) || utils.IsNull(reader.provisioning) || utils.IsNull(reader.administrators) {
		return approvalpolicy.ErrNotReady
	}
	return reader.locker.Run(ctx, tenantID, func(tx context.Context) error {
		if err := reader.provisioning.Require(tx, tenantID); err != nil {
			return err
		}
		count, err := reader.administrators.Count(tx, tenantID)
		if err != nil {
			return err
		}
		if count < 1 {
			return approvalpolicy.ErrNotReady
		}
		return reader.requirePolicies(tx, tenantID)
	})
}

func (reader *Readiness) requirePolicies(ctx context.Context, tenantID string) error {
	db := coredatabase.TransactionDB(ctx, reader.db)
	var payload string
	result := db.Raw(queries.LatestReceipt, tenantID).Scan(&payload)
	if result.Error != nil {
		return result.Error
	}
	var receipt approvalpolicy.Receipt
	if utils.IsNotEqual(result.RowsAffected, 1) || json.Unmarshal([]byte(payload), &receipt) != nil || utils.IsNotEqual(len(receipt.Policies), kind.RequiredPolicyCount) {
		return approvalpolicy.ErrNotReady
	}
	expected := map[kind.RequestType]bool{kind.AccountLifecycleChange: true, kind.RoleLifecycleChange: true, kind.RolePermissionChange: true, kind.RoleAssignmentChange: true}
	for _, revision := range receipt.Policies {
		if !expected[revision.Type] || revision.Version < 1 {
			return approvalpolicy.ErrNotReady
		}
		delete(expected, revision.Type)
		if err := requireRevision(db, tenantID, revision); err != nil {
			return err
		}
	}
	return nil
}
