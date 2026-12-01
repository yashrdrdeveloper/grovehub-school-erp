package constants

import (
	"errors"
	"time"
)

const SchemaCheckTimeout = 5 * time.Second

var (
	ErrDatabaseRequired    = errors.New("identity requires PostgreSQL")
	ErrDatabaseInvalid     = errors.New("identity requires an initialized database")
	ErrFoundationRequired  = errors.New("identity requires Foundation")
	ErrIntegrationRequired = errors.New("identity requires Integration")
	ErrEventStoreRequired  = errors.New("identity requires Infrastructure event store")
	ErrTenantStateRequired = errors.New("identity requires authoritative tenant state")
	ErrSchemaRequired      = errors.New("identity schema migrations required")
)
