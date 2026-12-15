package launcher

import (
	bootstrapimpl "grovehub/launcher/internal/src/bootstrap/impl"
	commandbootstrap "grovehub/launcher/internal/src/operations/command/bootstrap"
)

var (
	Run                    = bootstrapimpl.RunDefault
	Execute                = commandbootstrap.Execute
	ExecuteContext         = commandbootstrap.ExecuteContext
	NewLogger              = bootstrapimpl.NewLogger
	NewPostgresDB          = bootstrapimpl.NewPostgresDB
	NewAuditPostgresDB     = bootstrapimpl.NewAuditPostgresDB
	ErrDatabaseURLRequired = bootstrapimpl.ErrDatabaseURLRequired
)
