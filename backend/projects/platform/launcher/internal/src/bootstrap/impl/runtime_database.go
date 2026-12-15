package impl

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/bootstrap/helpers"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceconfiguration/constants"
	"grovehub/libs/core/utils"
)

type postgresIdentity struct {
	Database  string
	Address   string
	Port      int
	StartedAt time.Time
}

type RuntimeDatabaseManager struct {
	opener     func(context.Context, string) (*gorm.DB, error)
	cleanup    *helpers.Cleanup
	databases  map[string]*gorm.DB
	identities map[string]postgresIdentity
}

func NewRuntimeDatabaseManager(opener func(context.Context, string) (*gorm.DB, error), cleanup *helpers.Cleanup, databases map[string]*gorm.DB) *RuntimeDatabaseManager {
	return &RuntimeDatabaseManager{opener: opener, cleanup: cleanup, databases: databases, identities: make(map[string]postgresIdentity)}
}

func (m *RuntimeDatabaseManager) Open(ctx context.Context, service string) (*gorm.DB, error) {
	if ctx == nil {
		return nil, errors.New("runtime database context required")
	}
	if !validateRuntimeService(service) {
		return nil, fmt.Errorf("unknown runtime database service %q", service)
	}
	if db := m.databases[service]; !utils.IsNull(db) {
		return db, nil
	}
	if m.opener == nil {
		return nil, fmt.Errorf(bootstrapconstants.DatabaseOpenerUnavailable, service)
	}
	openCtx, cancel := context.WithTimeout(ctx, bootstrapconstants.ServiceDatabaseTimeout)
	defer cancel()
	db, err := m.opener(openCtx, service)
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.OpenServiceDatabaseError, service, err)
	}
	if utils.IsNull(db) {
		return nil, fmt.Errorf(bootstrapconstants.NilServiceDatabaseError, service)
	}
	raw, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf(bootstrapconstants.AccessServicePoolError, service, err)
	}
	if err := m.cleanup.AddContext(func(context.Context) error { return raw.Close() }); err != nil {
		return nil, errors.Join(err, raw.Close())
	}
	var identity postgresIdentity
	if err := db.WithContext(openCtx).Raw(bootstrapconstants.DatabaseIdentityQuery).Scan(&identity).Error; err != nil {
		return nil, fmt.Errorf(bootstrapconstants.IdentifyRuntimeDatabaseError, service, err)
	}
	for existing, previous := range m.identities {
		if previous != identity {
			return nil, fmt.Errorf(bootstrapconstants.DatabaseIdentityMismatch, existing, service)
		}
	}
	m.identities[service] = identity
	m.databases[service] = db
	return db, nil
}

func validateRuntimeService(service string) bool {
	switch service {
	case serviceconfigurationconstants.Registry, serviceconfigurationconstants.Infrastructure, serviceconfigurationconstants.Foundation, serviceconfigurationconstants.Integration, serviceconfigurationconstants.Identity, serviceconfigurationconstants.Audit:
		return true
	default:
		return false
	}
}
