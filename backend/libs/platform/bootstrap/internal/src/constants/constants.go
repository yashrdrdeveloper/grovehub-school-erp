// Package constants contains stable Platform bootstrap values.
package constants

import "grovehub/libs/platform/bootstrap/internal/src/contracts"

const (
	BusinessDatabase contracts.DatabaseTarget = iota
	AuditDatabase
)

const (
	Public     contracts.RouteAccess = "PUBLIC"
	Protected  contracts.RouteAccess = "PROTECTED"
	Restricted contracts.RouteAccess = "RESTRICTED"
)

const (
	External contracts.RouteExposure = "EXTERNAL"
	Internal contracts.RouteExposure = "INTERNAL"
)
