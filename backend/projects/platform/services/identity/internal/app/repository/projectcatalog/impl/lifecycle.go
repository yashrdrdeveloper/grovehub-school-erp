package impl

import (
	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/repository/authority"
)

type lifecycle struct {
	db     *gorm.DB
	lookup session.TenantStateLookup
	locker authority.Locker
}

var _ projectcatalog.Lifecycle = (*lifecycle)(nil)

func NewLifecycle(db *gorm.DB, lookup session.TenantStateLookup, locker authority.Locker) projectcatalog.Lifecycle {
	return &lifecycle{db: db, lookup: lookup, locker: locker}
}
