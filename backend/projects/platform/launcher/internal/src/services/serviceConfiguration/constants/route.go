package constants

import "net/http"

const (
	ServiceName    = "launcher-service-configuration"
	RoutePath      = "/platform/r/config"
	Capability     = "internal.platform.service-configuration.read"
	TargetScope    = "PLATFORM"
	Registry       = "registry"
	Infrastructure = "infrastructure"
	Foundation     = "foundation"
	Integration    = "integration"
	Identity       = "identity"
	Audit          = "audit"
)

const RoutePattern = http.MethodGet + " " + RoutePath
