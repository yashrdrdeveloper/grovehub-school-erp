package impl

import (
	"grovehub/launcher/internal/src/bootstrap"
	serverimpl "grovehub/launcher/internal/src/server/impl"
)

func DefaultDependencies() bootstrap.Dependencies {
	return bootstrap.Dependencies{
		OpenServiceDatabase: NewServicePostgresDB,
		NewServer:           serverimpl.New,
		NewGRPCServer:       serverimpl.NewWithGRPC,
	}
}
