package constants

import "time"

const (
	TenantScopeLevel  = "TENANT"
	DefaultClaimLease = 30 * time.Second
	LeaseLostMessage  = "messaging delivery lease lost"
)
