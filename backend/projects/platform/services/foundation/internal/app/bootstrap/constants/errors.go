package constants

import "errors"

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
