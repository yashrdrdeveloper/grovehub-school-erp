package impl

import (
	"grovehub/launcher/internal/src/bootstrap"
	serverimpl "grovehub/launcher/internal/src/server/impl"
)

func DefaultDependencies() bootstrap.Dependencies {
	return bootstrap.Dependencies{
		OpenDatabase:      NewPostgresDB,
		OpenAuditDatabase: NewAuditPostgresDB,
		NewServer:         serverimpl.New,
	}
}
