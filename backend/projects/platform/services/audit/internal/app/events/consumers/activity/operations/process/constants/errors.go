package constants

import "errors"

// ErrRepositoryRequired is retryable: no delivery can be acknowledged without persistence.
var ErrRepositoryRequired = errors.New("audit activity repository required")
