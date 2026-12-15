package constants

import "time"

const (
	RunnerRequiredMessage                = "Identity RBAC command runner required"
	BootstrapCommand                     = "bootstrap"
	DiagnosticPrefix                     = "identity-rbac-provision:"
	PoliciesCommand                      = "policies"
	TenantFlag                           = "tenant-id"
	DatabaseFlag                         = "database"
	OperatorIDFlag                       = "operator-id"
	InputFlag                            = "input"
	SHA256Flag                           = "sha256"
	ConfirmOfflineMaintenanceFlag        = "confirm-offline-maintenance"
	TenantFlagDescription                = "Exact Registry tenant UUID"
	DatabaseFlagDescription              = "Expected PostgreSQL database"
	OperatorIDFlagDescription            = "Operator audit UUID"
	InputFlagDescription                 = "Reviewed manifest JSON"
	SHA256FlagDescription                = "SHA-256 of reviewed bytes"
	ConfirmOfflineMaintenanceDescription = "Confirm writers stopped and Registry tenant ownership verified"
	CurrentDatabaseQuery                 = "SELECT current_database()"
	MaximumExecutionTime                 = 5 * time.Minute
)
