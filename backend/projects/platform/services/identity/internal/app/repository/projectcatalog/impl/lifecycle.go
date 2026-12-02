package impl

import (
	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
)

type lifecycle struct {
	db     *gorm.DB
	lookup session.TenantStateLookup
}

var _ projectcatalog.Lifecycle = (*lifecycle)(nil)

func NewLifecycle(db *gorm.DB, lookup session.TenantStateLookup) projectcatalog.Lifecycle {
	return &lifecycle{db: db, lookup: lookup}
}
