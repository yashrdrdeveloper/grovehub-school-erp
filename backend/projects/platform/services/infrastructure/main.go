// Package infrastructure exposes the service bootstrap and explicit client capabilities.
package infrastructure

import (
	"gorm.io/gorm"
	"grovehub/services/infrastructure/client/messaging"
	"grovehub/services/infrastructure/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/infrastructure/internal/app/bootstrap/impl"

)

type Module = bootstrap.Runtime
type Dependencies = bootstrap.Dependencies
type Service = bootstrap.Service

// Bootstrap is the common typed service entry point.
func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

func NewEventStore(db *gorm.DB) messaging.EventStore {
	return bootstrapimpl.NewEventStore(db)
}

func NewReplaySource(db *gorm.DB) messaging.ReplaySource {
	return bootstrapimpl.NewReplaySource(db)
}
