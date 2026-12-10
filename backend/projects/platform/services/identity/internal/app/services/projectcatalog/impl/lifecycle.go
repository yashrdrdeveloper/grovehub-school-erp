package impl

import (
	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	featurerepo "grovehub/services/identity/internal/app/repository/feature"
	permissionrepo "grovehub/services/identity/internal/app/repository/permission"
	tenantfeaturerepo "grovehub/services/identity/internal/app/repository/tenantfeature"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

type lifecycle struct {
	db             *gorm.DB
	lookup         session.TenantStateLookup
	locker         authority.Locker
	validator      projectcatalogvalidator.Validator
	features       featurerepo.ProjectLifecycleRepository
	permissions    permissionrepo.ProjectLifecycleRepository
	tenantFeatures tenantfeaturerepo.ChangeRepository
}

var _ projectcatalog.Lifecycle = (*lifecycle)(nil)

func NewLifecycle(db *gorm.DB, lookup session.TenantStateLookup, locker authority.Locker, validator projectcatalogvalidator.Validator, features featurerepo.ProjectLifecycleRepository, permissions permissionrepo.ProjectLifecycleRepository, tenantFeatures tenantfeaturerepo.ChangeRepository) projectcatalog.Lifecycle {
	return &lifecycle{db: db, lookup: lookup, locker: locker, validator: validator, features: features, permissions: permissions, tenantFeatures: tenantFeatures}
}
