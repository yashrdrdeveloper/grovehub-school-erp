package constants

import "time"

const (
	InfrastructureReplaySourceRequiredMessage = "Infrastructure replay source is required"
	DatabaseFlag                              = "database"
	DatabaseURL                               = "AUDIT_DATABASE_URL"
	Timeout                                   = 15 * time.Second
	Success                                   = 0
	Failure                                   = 1
)
