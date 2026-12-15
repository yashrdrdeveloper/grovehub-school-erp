package errorcode

const (
	RegistryDatabaseOwnerRequiredMessage                 = "registry initialization requires the database owner"
	AccessRegistryMigrationDatabaseFormat                = "access Registry migration database: %w"
	RegistryWorkloadsAlreadyInitializedMessage           = "registry workloads already initialized"
	AdministratorKeyExpiredDuringInitializationMessage   = "administrator key expired during initialization"
	AdministratorKeyMustAlreadyBeValidMessage            = "administrator key must already be valid"
	RegistryCapabilityProvisioningUnavailableMessage     = "registry capability provisioning unavailable"
	RegistryCapabilityRepositoryUnavailableMessage       = "registry capability repository unavailable"
	RegistryDatabaseAndDeploymentAudienceRequiredMessage = "registry database and deployment audience required"
	RegistryDatabaseAndLiveContextRequiredMessage        = "registry database and live context required"
	RegistryMigrationsRequireADatabaseMessage            = "registry migrations require a database"
)
