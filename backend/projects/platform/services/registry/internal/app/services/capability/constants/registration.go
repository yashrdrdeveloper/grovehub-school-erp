package constants

const (
	MaximumRegisteredCapabilities        = 100
	CapabilityCodePattern                = `^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_-]*)+$`
	RegistryCapabilityNamespacePrefix    = "registry."
	CapabilityScopeKeySeparator          = "\x00"
	InvalidCapabilityRegistrationMessage = "invalid capability registration"
	CapabilityRegistrationDeniedMessage  = "capability registration requires an authorized provider workload"
)
