// Package registry exposes the project-independent Registry service bootstrap.
package registry

import (
	"context"

	"gorm.io/gorm"

	"grovehub/services/registry/internal/app/bootstrap"
	"grovehub/services/registry/internal/app/bootstrap/administrator"
	bootstrapimpl "grovehub/services/registry/internal/app/bootstrap/impl"
)

type Service = bootstrap.Service
type Dependencies = bootstrap.Dependencies
type Module = bootstrap.Runtime

func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

type AdministratorInput = administrator.Input

// ErrAlreadyInitialized indicates that Registry already has workload records.
var ErrAlreadyInitialized = administrator.ErrAlreadyInitialized

// InitializeAdministrator provisions the first administrator using an explicitly
// supplied database connection. It must only be called by trusted offline tooling.
func InitializeAdministrator(ctx context.Context, db *gorm.DB, input AdministratorInput) (string, error) {
	return administrator.Initialize(ctx, db, input)
}
