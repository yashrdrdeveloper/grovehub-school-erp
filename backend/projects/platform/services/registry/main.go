// Package registry exposes the project-independent Registry service bootstrap.
package registry

import (
	"context"
	"net/http"

	"gorm.io/gorm"

	"grovehub/libs/platform/session"
	authorizationrepo "grovehub/services/registry/internal/app/repository/authorization/impl"

	"grovehub/services/registry/client/project"
	"grovehub/services/registry/client/tenant"
	"grovehub/services/registry/client/workload"
	"grovehub/services/registry/internal/app/bootstrap"
	"grovehub/services/registry/internal/app/bootstrap/administrator"
	bootstrapimpl "grovehub/services/registry/internal/app/bootstrap/impl"
	projectimpl "grovehub/services/registry/internal/app/client/project/impl"
	tenantimpl "grovehub/services/registry/internal/app/client/tenant/impl"
	workloadimpl "grovehub/services/registry/internal/app/client/workload/impl"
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

// Client constructors require an explicitly supplied authenticated handler.
// They never grant access simply because a call originates in-process.
func NewProjectClient(handler http.Handler) project.Client {
	return projectimpl.NewProjectClient(handler)
}

func NewTenantClient(handler http.Handler) tenant.Client {
	return tenantimpl.NewTenantClient(handler)
}

func NewWorkloadClient(handler http.Handler) workload.Client {
	return workloadimpl.NewWorkloadClient(handler)
}

// NewTenantStateLookup exposes the local authoritative ownership resolver.
// Only trusted runtime composition should receive the database dependency.
func NewTenantStateLookup(db *gorm.DB) session.TenantStateLookup {
	return authorizationrepo.NewTenantStateLookup(db)
}
