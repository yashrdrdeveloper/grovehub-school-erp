// Package infrastructure exposes the typed runtime bootstrap and operator data sources.
package infrastructure

import (
	"gorm.io/gorm"

	"grovehub/services/infrastructure/bootstrap"
	"grovehub/services/infrastructure/client/messaging"
	mapperimpl "grovehub/services/infrastructure/internal/app/mappers/messaging/impl"
	repositoryimpl "grovehub/services/infrastructure/internal/app/repository/messaging/impl"
	eventstoreimpl "grovehub/services/infrastructure/internal/app/services/eventstore/impl"
	publishedimpl "grovehub/services/infrastructure/internal/app/services/replaysource/operations/published/impl"
	validatorimpl "grovehub/services/infrastructure/internal/app/validators/messaging/impl"
)

func Bootstrap() bootstrap.Bootstrap { return bootstrap.New() }

func NewEventStore(db *gorm.DB) messaging.EventStore {
	return eventstoreimpl.New(repositoryimpl.New(db), validatorimpl.New(), mapperimpl.New())
}

func NewReplaySource(db *gorm.DB) messaging.ReplaySource {
	return publishedimpl.New(repositoryimpl.New(db))
}
