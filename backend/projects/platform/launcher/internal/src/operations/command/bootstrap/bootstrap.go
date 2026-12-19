package bootstrap

import bootstrapimpl "grovehub/launcher/internal/src/operations/command/bootstrap/impl"

var (
	New                         = bootstrapimpl.New
	NewIdentityFoundationClient = bootstrapimpl.NewIdentityFoundationClient
	NewWithServices             = bootstrapimpl.NewWithServices
	Dispatch                    = bootstrapimpl.Dispatch
	Execute                     = bootstrapimpl.Execute
	ExecuteContext              = bootstrapimpl.ExecuteContext
)
