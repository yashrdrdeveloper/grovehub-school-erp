package constants

import "time"

const (
	LoadConfigurationErrorFormat       = "load launcher configuration: %w"
	RegistryAudienceRequired           = "Registry audience required"
	CollectCapabilitiesError           = "collect provider capabilities: %w"
	RegisterCapabilitiesError          = "register provider capabilities: %w"
	CollectRoutesError                 = "collect service routes: %w"
	BuildGatewayError                  = "build Gateway: %w"
	StartServicesError                 = "start service runtimes: %w"
	InitializeRegistryError            = "initialize Registry: %w"
	InitializeInfrastructureError      = "initialize Infrastructure: %w"
	InitializeFoundationError          = "initialize Foundation: %w"
	InitializeIntegrationError         = "initialize Integration: %w"
	InitializeIdentityError            = "initialize Identity: %w"
	InitializeAuditError               = "initialize Audit: %w"
	ServiceDependencyOrderError        = "service %s depends on %s, which must be configured first"
	DuplicateServiceConfigurationError = "duplicate service configuration %s"
	MissingTypedServiceBootstrapError  = "service configuration %s has no typed bootstrap"
	ServiceConfigurationCountError     = "service configuration count %d does not match bootstrap count %d"
	DatabaseOpenerUnavailable          = "service database opener is unavailable for %s"
	OpenServiceDatabaseError           = "open %s runtime database: %w"
	NilServiceDatabaseError            = "open %s runtime database: opener returned nil database"
	AccessServicePoolError             = "access %s runtime database pool: %w"
	IdentifyRuntimeDatabaseError       = "identify %s runtime database: %w"
	DatabaseIdentityMismatch           = "%s and %s runtime databases must share one PostgreSQL database for transactional outbox writes"

	ReadinessProbeTimeout      = 2 * time.Second
	ServiceDatabaseTimeout     = 5 * time.Second
	ApplicationShutdownTimeout = 30 * time.Second
)
