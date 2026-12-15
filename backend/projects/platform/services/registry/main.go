// Package registry exposes the project-independent Registry service bootstrap.
package registry

import (
	"context"
	"net/http"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"

	servicebootstrap "grovehub/services/registry/bootstrap"
	"grovehub/services/registry/client/capability"
	"grovehub/services/registry/client/project"
	"grovehub/services/registry/client/tenant"
	"grovehub/services/registry/client/workload"
	internalbootstrap "grovehub/services/registry/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/registry/internal/app/bootstrap/impl"
	administrator "grovehub/services/registry/internal/app/strategies/command/bootstrapadmin/initialization"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }

type AdministratorInput = administrator.Input

// ErrAlreadyInitialized indicates that Registry already has workload records.
var ErrAlreadyInitialized = administrator.ErrAlreadyInitialized

// InitializeAdministrator provisions the first administrator using an explicitly
// supplied database connection. It must only be called by trusted offline tooling.
func InitializeAdministrator(ctx context.Context, db *gorm.DB, input AdministratorInput) (string, error) {
	return administrator.Initialize(ctx, db, input)
}

// Client constructors require an explicitly supplied authenticated handler.
// They never grant access simply because a call originates in-process.
func NewProjectClient(handler http.Handler) project.Client {
	return bootstrapimpl.NewProjectClient(handler)
}

func NewCapabilityClient(handler http.Handler) capability.Client {
	return bootstrapimpl.NewCapabilityClient(handler)
}

func NewTenantClient(handler http.Handler) tenant.Client {
	return bootstrapimpl.NewTenantClient(handler)
}

func NewWorkloadClient(handler http.Handler) workload.Client {
	return bootstrapimpl.NewWorkloadClient(handler)
}

// NewTenantStateLookup exposes the local authoritative ownership resolver.
// Only trusted runtime composition should receive the database dependency.
func NewTenantStateLookup(db *gorm.DB) session.TenantStateLookup {
	return bootstrapimpl.NewTenantStateLookup(db)
}
