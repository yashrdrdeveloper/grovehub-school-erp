package impl

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"gorm.io/gorm"

	bootstrapconstants "grovehub/launcher/internal/src/bootstrap/constants"
	"grovehub/launcher/internal/src/config/database/helpers"
	serviceconfigurationconstants "grovehub/launcher/internal/src/services/serviceConfiguration/constants"
	coredatabase "grovehub/libs/core/database"
)

var ErrDatabaseURLRequired = errors.New(bootstrapconstants.DatabaseURLRequiredMessage)
var ErrServiceDatabaseURLRequired = errors.New(bootstrapconstants.ServiceDatabaseURLRequiredMessage)
var ErrUnexpectedServiceDatabaseRole = errors.New(bootstrapconstants.UnexpectedServiceDatabaseRoleMessage)

// PostgresPools owns business and Audit pool setup. The opener supplies the
// GORM transport, while limits, health checks and ownership remain here.
type PostgresPools struct {
	open func(string) (*gorm.DB, error)
}

func NewPostgresPools(open func(string) (*gorm.DB, error)) PostgresPools {
	return PostgresPools{open: open}
}

func NewPostgresDB(ctx context.Context) (*gorm.DB, error) {
	return NewPostgresPools(coredatabase.NewDB).Business(ctx)
}

// NewServicePostgresDB opens a pool authenticated as the named service's
// least-privilege runtime role. DATABASE_URL is reserved for migrations and
// operator administration; it is never used as a runtime fallback.
func NewServicePostgresDB(ctx context.Context, service string) (*gorm.DB, error) {
	service = strings.ToLower(strings.TrimSpace(service))
	variable := strings.ToUpper(service) + bootstrapconstants.ServiceDatabaseURLEnvSuffix
	dsn := strings.TrimSpace(os.Getenv(variable))
	if dsn == "" {
		return nil, fmt.Errorf(bootstrapconstants.ServiceDatabaseURLErrorFormat, ErrServiceDatabaseURLRequired, variable)
	}
	db, _, err := NewPostgresPools(coredatabase.NewDB).Service(ctx, service, dsn)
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
	db, raw, err := p.openPostgresWithLimits(ctx, dsn, open, idle)
	if err != nil {
		return nil, nil, err
	}
	var currentRole string
	if err := db.Raw(bootstrapconstants.CurrentUserQuery).Scan(&currentRole).Error; err != nil {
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
	databaseURL, err := databaseURL()
	if err != nil {
		return nil, nil, err
	}

	return p.openPostgres(ctx, databaseURL, bootstrapconstants.PlatformPoolPrefix, bootstrapconstants.PlatformPoolMaxOpen, bootstrapconstants.PlatformPoolMaxIdle)
}

func (p PostgresPools) openPostgres(ctx context.Context, databaseURL, prefix string, defaultOpen, defaultIdle int) (*gorm.DB, *sql.DB, error) {
	open, idle, err := helpers.PoolLimits(prefix, defaultOpen, defaultIdle)
	if err != nil {
		return nil, nil, err
	}
	return p.openPostgresWithLimits(ctx, databaseURL, open, idle)
}

func (p PostgresPools) openPostgresWithLimits(ctx context.Context, databaseURL string, open, idle int) (*gorm.DB, *sql.DB, error) {
	db, err := p.open(databaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf(bootstrapconstants.CreatePostgresErrorFormat, err)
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

func databaseURL() (string, error) {
	databaseURL := strings.TrimSpace(os.Getenv(bootstrapconstants.DatabaseURLEnv))
	if databaseURL == "" {
		return "", ErrDatabaseURLRequired
	}

	return databaseURL, nil
}

// NewAuditPostgresDB uses the business pool unless Audit has an explicitly
// configured database URL. An explicit Audit URL always gets its own pool,
// even when it points at the same PostgreSQL database.
func NewAuditPostgresDB(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	return NewPostgresPools(coredatabase.NewDB).Audit(ctx, shared)
}

func (p PostgresPools) Audit(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	dsn := strings.TrimSpace(os.Getenv(bootstrapconstants.AuditDatabaseURLEnv))
	if dsn == "" {
		if shared != nil {
			return shared, func() {}, nil
		}
		dsn = strings.TrimSpace(os.Getenv(bootstrapconstants.DatabaseURLEnv))
	}
	if dsn == "" {
		return nil, nil, ErrDatabaseURLRequired
	}
	db, raw, err := p.openPostgres(ctx, dsn, bootstrapconstants.AuditPoolPrefix, bootstrapconstants.AuditPoolMaxOpen, bootstrapconstants.AuditPoolMaxIdle)
	if err != nil {
		return nil, nil, errors.New(bootstrapconstants.OpenAuditDatabaseMessage)
	}

	return db, func() {
		_ = raw.Close()
	}, nil
}
