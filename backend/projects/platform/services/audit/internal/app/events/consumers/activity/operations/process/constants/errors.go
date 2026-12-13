package constants

import "errors"

// ErrRepositoryRequired is retryable: a delivery cannot be acknowledged without persistence.
var ErrRepositoryRequired = errors.New("audit activity repository required")
