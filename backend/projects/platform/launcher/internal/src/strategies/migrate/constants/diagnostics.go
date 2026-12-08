package constants

import "time"

import commandconstants "grovehub/launcher/internal/src/operations/command/constants"

const (
	UsageFormat                = "usage: " + commandconstants.ExecutableName + " " + commandconstants.MigrateCommandName + " %s\n"
	OpenMigrationDatabaseError = "open migration database: %v\n"
	MigrateTargetErrorFormat   = "migrate %s: %v\n"
	OpenAuditDatabaseError     = "open Audit migration database: %w"
	MigrateTargetError         = "migrate %s: %w"
	MigrationTimeout           = 10 * time.Minute
)
