package rbac_test

import (
	"gorm.io/gorm"

	registrybootstrap "grovehub/services/identity/internal/app/bootstrap/registry"
	featureimpl "grovehub/services/identity/internal/app/repository/feature/impl"
	permissionimpl "grovehub/services/identity/internal/app/repository/permission/impl"
	receiptimpl "grovehub/services/identity/internal/app/repository/tenantrbacprovisionreceipt/impl"
	authorityimpl "grovehub/services/identity/internal/app/services/authorization/authority/impl"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	provisionreadinessimpl "grovehub/services/identity/internal/app/services/rbacprovision/readiness/impl"
	"grovehub/services/identity/internal/app/services/registry"
)

func newRegistryService(db *gorm.DB) registry.Service {
	administrators := authorityimpl.NewAdministratorReader(db)
	return registrybootstrap.New(featureimpl.New(db), permissionimpl.New(db), authorityimpl.NewGlobalGuard(db, administrators))
}

func newRBACReadiness(db *gorm.DB) rbacprovision.Readiness {
	return provisionreadinessimpl.NewReadiness(receiptimpl.NewReader(db))
}
