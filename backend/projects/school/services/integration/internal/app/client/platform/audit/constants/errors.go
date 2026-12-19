package constants

import "errors"

var (
	ErrConfigurationRequired = errors.New("Platform Audit client requires a base URL and HTTP client")
)
