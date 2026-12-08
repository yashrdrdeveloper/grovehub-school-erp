package constants

import "time"

const (
	DatabaseURLRequiredMessage               = "DATABASE_URL is required"
	ServiceDatabaseURLRequiredMessage        = "service database URL is required"
	UnexpectedServiceDatabaseRoleMessage     = "service database URL does not use the required service runtime role"
	DatabaseURLEnv                           = "DATABASE_URL"
	AuditDatabaseURLEnv                      = "AUDIT_DATABASE_URL"
	ServiceDatabaseURLEnvSuffix              = "_DATABASE_URL"
	ServiceRuntimeRolePrefix                 = "grovehub_"
	ServiceRuntimeRoleSuffix                 = "_runtime"
	CurrentUserQuery                         = "SELECT current_user"
	CurrentDatabaseQuery                     = "SELECT current_database()"
	DatabaseIdentityQuery                    = "SELECT current_database(), COALESCE(inet_server_addr()::text, 'local'), COALESCE(inet_server_port(), 0), pg_postmaster_start_time()"
	ServiceDatabaseURLErrorFormat            = "%w: %s"
	UnexpectedServiceDatabaseRoleErrorFormat = "%w: %s"
	CreatePostgresErrorFormat                = "create postgres gorm db: %w"
	AccessPostgresSQLErrorFormat             = "access postgres sql db: %w"
	PingPostgresErrorFormat                  = "ping postgres gorm db: %w"
	InvalidServiceDatabaseMessage            = "unknown platform service database"
	VerifyServiceRoleMessage                 = "could not verify service database role"
	OpenAuditDatabaseMessage                 = "could not open Audit PostgreSQL database"

	ServicePoolPrefixSuffix = "_DB"
	ServicePoolMaxOpen      = 10
	ServicePoolMaxIdle      = 3
	PlatformPoolPrefix      = "PLATFORM_DB"
	PlatformPoolMaxOpen     = 20
	PlatformPoolMaxIdle     = 5
	AuditPoolPrefix         = "AUDIT_DB"
	AuditPoolMaxOpen        = 5
	AuditPoolMaxIdle        = 2

	PoolIdleConnectionTimeout = 5 * time.Minute
	PoolConnectionLifetime    = 30 * time.Minute
)
