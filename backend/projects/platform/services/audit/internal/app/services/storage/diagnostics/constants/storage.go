package constants

import "errors"

const ExpectedTableCount = 4

var (
	ErrDatabaseRequired = errors.New("audit storage inspection requires an exact database name")
	ErrDatabaseMismatch = errors.New("configured Audit database does not match expected database")
	ErrIncompleteSchema = errors.New("Audit storage schema is incomplete")
)
