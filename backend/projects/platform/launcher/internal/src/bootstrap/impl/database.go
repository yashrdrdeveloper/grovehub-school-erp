package impl

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"

	"grovehub/launcher/internal/src/config/database/helpers"
	coredatabase "grovehub/libs/core/database"
)

const databaseURLEnv = "DATABASE_URL"

var ErrDatabaseURLRequired = errors.New("DATABASE_URL is required")
var ErrServiceDatabaseURLRequired = errors.New("service database URL is required")
var ErrUnexpectedServiceDatabaseRole = errors.New("service database URL does not use the required service runtime role")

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
	variable := strings.ToUpper(service) + "_DATABASE_URL"
	dsn := strings.TrimSpace(os.Getenv(variable))
	if dsn == "" {
		return nil, fmt.Errorf("%w: %s", ErrServiceDatabaseURLRequired, variable)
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
		return nil, nil, errors.New("unknown platform service database")
	}
	open, idle, err := helpers.PoolLimits(strings.ToUpper(service)+"_DB", 10, 3)
	if err != nil {
		return nil, nil, err
	}
	db, raw, err := p.openPostgresWithLimits(ctx, dsn, open, idle)
	if err != nil {
		return nil, nil, err
	}
	var currentRole string
	if err := db.Raw("SELECT current_user").Scan(&currentRole).Error; err != nil {
		_ = raw.Close()
		return nil, nil, errors.New("could not verify service database role")
	}
	expected := "grovehub_" + service + "_runtime"
	if currentRole != expected {
		_ = raw.Close()
		return nil, nil, fmt.Errorf("%w: %s", ErrUnexpectedServiceDatabaseRole, expected)
	}
	return db, raw, nil
}

func allowedPlatformService(service string) bool {
	switch service {
	case "audit", "foundation", "identity", "infrastructure", "integration", "registry":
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

	return p.openPostgres(ctx, databaseURL, "PLATFORM_DB", 20, 5)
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
		return nil, nil, fmt.Errorf("create postgres gorm db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("access postgres sql db: %w", err)
	}

	sqlDB.SetMaxOpenConns(open)
	sqlDB.SetMaxIdleConns(idle)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("ping postgres gorm db: %w", err)
	}

	return db, sqlDB, nil
}

func databaseURL() (string, error) {
	databaseURL := strings.TrimSpace(os.Getenv(databaseURLEnv))
	if databaseURL == "" {
		return "", ErrDatabaseURLRequired
	}

	return databaseURL, nil
}

// NewAuditPostgresDB owns a pool separate from the business pool. The Audit URL
// may target the same PostgreSQL database, but transactions never share a pool.
func NewAuditPostgresDB(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	return NewPostgresPools(coredatabase.NewDB).Audit(ctx, shared)
}

func (p PostgresPools) Audit(ctx context.Context, shared *gorm.DB) (*gorm.DB, func(), error) {
	dsn := strings.TrimSpace(os.Getenv("AUDIT_DATABASE_URL"))
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv(databaseURLEnv))
	}
	if dsn == "" {
		return nil, nil, ErrDatabaseURLRequired
	}
	db, raw, err := p.openPostgres(ctx, dsn, "AUDIT_DB", 5, 2)
	if err != nil {
		return nil, nil, errors.New("could not open Audit PostgreSQL database")
	}

	return db, func() {
		_ = raw.Close()
	}, nil
}
