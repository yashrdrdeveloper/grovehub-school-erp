package constants

import "time"

const (
	Name                     = "registry-list-tenants"
	DatabaseProviderRequired = "registry database provider required"
	OpenDatabaseFailure      = "could not open registry database"
	ListTenantsFailure       = "could not list Registry tenants:"
	ContextTimeout           = 30 * time.Second
	TenantOutputFormat       = "%s\t%s\t%s\t%s\n"
)
