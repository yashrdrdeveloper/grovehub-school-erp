package constants

import "errors"

const (
	MigrationDatabaseAccessErrorFormat      = "access Foundation migration database: %w"
	SchemaCheckErrorFormat                  = "%w: %w"
	OperatorPersonClientDependenciesMessage = "Foundation operator Person client requires database and event store"
)

var (
	ErrDatabaseRequired          = errors.New("foundation bootstrap requires a database")
	ErrEventStoreRequired        = errors.New("foundation bootstrap requires an event store")
	ErrAuthorizationRequired     = errors.New("foundation bootstrap requires Registry authorization")
	ErrDatabaseInvalid           = errors.New("foundation bootstrap requires an initialized database")
	ErrMigrationDatabaseRequired = errors.New("foundation migrations require a database")
	ErrSchemaCheckRequired       = errors.New("foundation schema check required")
	ErrPersonSchemaRequired      = errors.New("foundation person migrations required")
	ErrContactSchemaRequired     = errors.New("foundation contact migrations required")
)
