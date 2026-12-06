// Package bootstrap exposes the typed runtime composition contract for identity.
package bootstrap

import (
	"context"

	"gorm.io/gorm"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	foundationperson "grovehub/services/foundation/client/person"
	registryaccessor "grovehub/services/identity/internal/app/accessor/registry"
	registryaccessorimpl "grovehub/services/identity/internal/app/accessor/registry/impl"
	internalbootstrap "grovehub/services/identity/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/identity/internal/app/bootstrap/impl"
	integrationmail "grovehub/services/integration/client/mail"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

// NewRegistryAccessor binds Registry's generic public contracts to Identity's
// local dependency boundary.
func NewRegistryAccessor(verifier authorization.Verifier, tenantState session.TenantStateLookup) registryaccessor.Accessor {
	return registryaccessorimpl.New(verifier, tenantState)
}

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }

// OperatorWithFoundationClientFactory wires Foundation's owner implementation
// into the trusted administrator CLI at the composition boundary.
func OperatorWithFoundationClientFactory(factory func(*gorm.DB) (foundationperson.Client, error)) platformbootstrap.Service[*gorm.DB] {
	return bootstrapimpl.NewOperatorBootstrapWithFoundation(factory)
}

// OperatorWithClients supplies owner clients to Identity's trusted operator
// workflows through public contracts at the composition boundary.
func OperatorWithClients(
	foundationFactory func(*gorm.DB) (foundationperson.Client, error),
	mailFactory func(context.Context) (integrationmail.Client, func(), error),
) platformbootstrap.Service[*gorm.DB] {
	return bootstrapimpl.NewOperatorBootstrapWithClients(foundationFactory, mailFactory)
}
