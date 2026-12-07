package migrate

import "time"

import commandconstants "grovehub/launcher/internal/src/operations/command/constants"

const (
	usageFormat                = "usage: " + commandconstants.ExecutableName + " " + commandconstants.MigrateCommandName + " %s\n"
	openMigrationDatabaseError = "open migration database: %v\n"
	migrateTargetErrorFormat   = "migrate %s: %v\n"
	openAuditDatabaseError     = "open Audit migration database: %w"
	migrateTargetError         = "migrate %s: %w"
	migrationTimeout           = 10 * time.Minute
)
