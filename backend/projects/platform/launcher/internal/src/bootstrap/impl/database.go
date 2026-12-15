package impl

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	databaseconfig "grovehub/launcher/internal/src/config/database"
	"grovehub/launcher/internal/src/config/database/helpers"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceconfiguration/constants"
	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
)

var ErrDatabaseURLRequired = databaseconfig.ErrOperatorURLRequired
var ErrServiceDatabaseURLRequired = databaseconfig.ErrRuntimeURLRequired
var ErrUnexpectedServiceDatabaseRole = errors.New(bootstrapconstants.UnexpectedServiceDatabaseRoleMessage)

// PostgresPools owns business and Audit pool setup. The opener supplies the
// GORM transport, while limits, health checks and ownership remain here.
type PostgresPools struct {
	open        func(string) (*gorm.DB, error)
	openContext func(context.Context, string) (*gorm.DB, error)
}

func NewPostgresPools(open func(string) (*gorm.DB, error)) PostgresPools {
	return PostgresPools{open: open}
}

func defaultPostgresPools() PostgresPools {
	return PostgresPools{openContext: coredatabase.NewDBContext}
}

func NewPostgresDB(ctx context.Context) (*gorm.DB, error) {
	return defaultPostgresPools().Business(ctx)
}

// NewServicePostgresDB opens a pool authenticated as the named service's
// least-privilege runtime role. DATABASE_URL is reserved for migrations and
// operator administration; it is never used as a runtime fallback.
func NewServicePostgresDB(ctx context.Context, service string) (*gorm.DB, error) {
	settings, err := databaseconfig.RuntimeFromEnv(service)
	if err != nil {
		return nil, err
	}
	return NewServicePostgresDBWithSettings(ctx, settings)
}

func NewServicePostgresDBWithSettings(ctx context.Context, settings databaseconfig.Runtime) (*gorm.DB, error) {
	db, _, err := defaultPostgresPools().serviceConfigured(ctx, settings.Service, settings.URL, settings.MaxOpen, settings.MaxIdle)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// Service opens one service pool and enforces its dedicated runtime login.
func (p PostgresPools) Service(ctx context.Context, service, dsn string) (*gorm.DB, *sql.DB, error) {
	service = strings.ToLower(strings.TrimSpace(service))
	if !allowedPlatformService(service) {
		return nil, nil, errors.New(bootstrapconstants.InvalidServiceDatabaseMessage)
	}
	open, idle, err := helpers.PoolLimits(strings.ToUpper(service)+bootstrapconstants.ServicePoolPrefixSuffix, bootstrapconstants.ServicePoolMaxOpen, bootstrapconstants.ServicePoolMaxIdle)
	if err != nil {
		return nil, nil, err
	}
	return p.serviceConfigured(ctx, service, dsn, open, idle)
}

func (p PostgresPools) serviceConfigured(ctx context.Context, service, dsn string, open, idle int) (*gorm.DB, *sql.DB, error) {
	service = strings.ToLower(strings.TrimSpace(service))
	if !allowedPlatformService(service) {
		return nil, nil, errors.New(bootstrapconstants.InvalidServiceDatabaseMessage)
	}
	db, raw, err := p.openPostgresWithLimits(ctx, dsn, open, idle)
	if err != nil {
		return nil, nil, err
	}
	var currentRole string
	if err := db.WithContext(ctx).Raw(bootstrapconstants.CurrentUserQuery).Scan(&currentRole).Error; err != nil {
		_ = raw.Close()
		return nil, nil, errors.New(bootstrapconstants.VerifyServiceRoleMessage)
	}
	expected := bootstrapconstants.ServiceRuntimeRolePrefix + service + bootstrapconstants.ServiceRuntimeRoleSuffix
	if currentRole != expected {
		_ = raw.Close()
		return nil, nil, fmt.Errorf(bootstrapconstants.UnexpectedServiceDatabaseRoleErrorFormat, ErrUnexpectedServiceDatabaseRole, expected)
	}
	return db, raw, nil
}

func allowedPlatformService(service string) bool {
	switch service {
	case serviceconfigurationconstants.Audit, serviceconfigurationconstants.Foundation,
		serviceconfigurationconstants.Identity, serviceconfigurationconstants.Infrastructure,
		serviceconfigurationconstants.Integration, serviceconfigurationconstants.Registry:
		return true
	default:
		return false
	}
}

func (p PostgresPools) Business(ctx context.Context) (*gorm.DB, error) {
	db, _, err := p.openBusiness(ctx)
	return db, err
}

func (p PostgresPools) openBusiness(ctx context.Context) (*gorm.DB, *sql.DB, error) {
	settings, err := databaseconfig.BusinessFromEnv()
	if err != nil {
		return nil, nil, err
	}
	return p.openPostgresWithLimits(ctx, settings.URL, settings.MaxOpen, settings.MaxIdle)
}

func (p PostgresPools) openPostgresWithLimits(ctx context.Context, databaseURL string, open, idle int) (*gorm.DB, *sql.DB, error) {
	if ctx == nil {
		return nil, nil, context.Canceled
	}
	var db *gorm.DB
	var err error
	if p.openContext != nil {
		db, err = p.openContext(ctx, databaseURL)
	} else if p.open != nil {
		db, err = p.open(databaseURL)
	} else {
		return nil, nil, errors.New("database opener required")
	}
	if err != nil {
		return nil, nil, fmt.Errorf(bootstrapconstants.CreatePostgresErrorFormat, err)
	}
	if utils.IsNull(db) {
		return nil, nil, errors.New(bootstrapconstants.NilServiceDatabaseError)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf(bootstrapconstants.AccessPostgresSQLErrorFormat, err)
	}

	sqlDB.SetMaxOpenConns(open)
	sqlDB.SetMaxIdleConns(idle)
	sqlDB.SetConnMaxIdleTime(bootstrapconstants.PoolIdleConnectionTimeout)
	sqlDB.SetConnMaxLifetime(bootstrapconstants.PoolConnectionLifetime)
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf(bootstrapconstants.PingPostgresErrorFormat, err)
	}

	return db, sqlDB, nil
}

// NewAuditPostgresDB uses the business pool unless Audit has an explicitly
// configured database URL. An explicit Audit URL always gets its own pool,
// even when it points at the same PostgreSQL database.
func NewAuditPostgresDB(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	return defaultPostgresPools().Audit(ctx, shared)
}

func (p PostgresPools) Audit(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	settings, err := databaseconfig.AuditFromEnv(shared != nil)
	if err != nil {
		return nil, nil, err
	}
	if settings.URL == "" && shared != nil {
		return shared, func() {}, nil
	}
	db, raw, err := p.openPostgresWithLimits(ctx, settings.URL, settings.MaxOpen, settings.MaxIdle)
	if err != nil {
		return nil, nil, errors.New(bootstrapconstants.OpenAuditDatabaseMessage)
	}

	return db, func() {
		_ = raw.Close()
	}, nil
}
