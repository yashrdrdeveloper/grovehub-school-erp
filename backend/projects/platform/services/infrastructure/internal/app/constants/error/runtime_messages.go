package errorcode

const (
	AccessInfrastructureMigrationDatabaseFormat                       = "access infrastructure migration database: %w"
	UnregisteredMessagingStrategyFormat                               = "strategy %q is not registered"
	InfrastructureMessagingRequiresTheSharedPOSTGRESQLDatabaseMessage = "infrastructure messaging requires the shared PostgreSQL database"
	InfrastructureMigrationsRequireADatabaseMessage                   = "infrastructure migrations require a database"
	InvalidConsumerGroupMessage                                       = "invalid consumer group"
	JetStreamAccountUnavailableMessage                                = "JetStream account unavailable"
	JetStreamUnavailableMessage                                       = "JetStream unavailable"
	MissingBrokerHealthContextMessage                                 = "missing broker health context"
	MissingMessagingConsumerDependenciesMessage                       = "messaging consumer dependencies are required"
	MissingScopedEventIdentityMessage                                 = "missing scoped event identity"
	NATSAuthenticationOrConnectionUnavailableMessage                  = "NATS authentication or connection unavailable"
)
