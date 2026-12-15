package rbac_test

import (
	"gorm.io/gorm"

	registrybootstrap "grovehub/services/identity/internal/app/bootstrap/impl/services/registry"
	featureimpl "grovehub/services/identity/internal/app/repository/feature/impl"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	receiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	provisionreadinessimpl "grovehub/services/identity/internal/app/services/rbacprovision/readiness/impl"
	"grovehub/services/identity/internal/app/services/registry"
)

func newRegistryService(db *gorm.DB) registry.Service {
	return registrybootstrap.New(featureimpl.New(db), permissionimpl.New(db), newGlobalGuard(db))
}

func newRBACReadiness(db *gorm.DB) rbacprovision.Readiness {
	return provisionreadinessimpl.NewReadiness(receiptimpl.NewReader(db))
}
