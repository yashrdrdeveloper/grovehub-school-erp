// Package bootstrap exposes the typed runtime composition contract for foundation.
package bootstrap

import (
	"gorm.io/gorm"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	foundationclient "grovehub/services/foundation/client/person"
	internalbootstrap "grovehub/services/foundation/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/foundation/internal/app/bootstrap/impl"
	"grovehub/services/infrastructure/client/messaging"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

// NewOperatorPersonClient exposes Foundation-owned Person resolution to trusted
// operator composition without exposing repositories or schema access.
func NewOperatorPersonClient(db *gorm.DB, events messaging.EventStore) (foundationclient.Client, error) {
	return bootstrapimpl.NewOperatorPersonClient(db, events)
}

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }
