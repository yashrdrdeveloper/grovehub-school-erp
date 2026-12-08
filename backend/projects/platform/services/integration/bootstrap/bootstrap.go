// Package bootstrap exposes the typed runtime composition contract for integration.
package bootstrap

import (
	"context"
	"errors"
	errorconstants "grovehub/services/integration/internal/app/constants/error"
	"os"
	"strings"

	"gorm.io/gorm"
	coredatabase "grovehub/libs/core/database"
	mailclient "grovehub/services/integration/client/mail"
	mailclientimpl "grovehub/services/integration/internal/app/client/mail/impl"
	mailservice "grovehub/services/integration/internal/app/services/mail/impl"

	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	identityaccessor "grovehub/services/integration/internal/app/accessor/identity"
	identityaccessorimpl "grovehub/services/integration/internal/app/accessor/identity/impl"
	registryaccessor "grovehub/services/integration/internal/app/accessor/registry"
	registryaccessorimpl "grovehub/services/integration/internal/app/accessor/registry/impl"
	internalbootstrap "grovehub/services/integration/internal/app/bootstrap"
	bootstrapconstants "grovehub/services/integration/internal/app/bootstrap/constants"
	bootstrapimpl "grovehub/services/integration/internal/app/bootstrap/impl"
	configconstants "grovehub/services/integration/internal/app/config/constants"
)

type Dependencies = internalbootstrap.Dependencies
type Runtime = internalbootstrap.Runtime
type Bootstrap = platformbootstrap.Bootstrap[Dependencies, Runtime]

func New() Bootstrap { return bootstrapimpl.NewBootstrap() }

// NewOperatorMailClient opens Integration's own runtime role for the trusted
// Identity operator. It never reuses Identity's database handle.
func NewOperatorMailClient(ctx context.Context) (mailclient.Client, func(), error) {
	dsn := strings.TrimSpace(os.Getenv(configconstants.IntegrationDatabaseURL))
	if dsn == "" {
		return nil, nil, errors.New(errorconstants.INTEGRATIONDATABASEURLIsRequiredMessage)
	}
	db, err := coredatabase.NewDB(dsn)
	if err != nil {
		return nil, nil, errors.New(errorconstants.CouldNotOpenIntegrationRuntimeDatabaseMessage)
	}
	raw, err := db.DB()
	if err != nil {
		return nil, nil, errors.New(errorconstants.CouldNotAccessIntegrationRuntimeDatabaseMessage)
	}
	if err := raw.PingContext(ctx); err != nil {
		_ = raw.Close()
		return nil, nil, errors.New(errorconstants.CouldNotConnectToIntegrationRuntimeDatabaseMessage)
	}
	var role string
	if err := db.Raw(bootstrapconstants.DatabaseOwnerQuery).Scan(&role).Error; err != nil || role != bootstrapconstants.RuntimeDatabaseRole {
		_ = raw.Close()
		return nil, nil, errors.New(errorconstants.IntegrationDatabaseMustUseGrovehubIntegrationRuntimeMessage)
	}
	return mailclientimpl.NewMailClient(mailservice.New(db)), func() { _ = raw.Close() }, nil
}

// NewRegistryAccessor binds Registry's generic public contracts to
// Integration's local dependency boundary.
func NewRegistryAccessor(verifier authorization.Verifier, tenantState session.TenantStateLookup) registryaccessor.Accessor {
	return registryaccessorimpl.New(verifier, tenantState)
}

// NewIdentityAccessor binds Integration's generic session verification port
// to Identity after the service runtimes have been composed.
func NewIdentityAccessor(resolve func() session.AccessVerifier) identityaccessor.Accessor {
	return identityaccessorimpl.New(resolve)
}

func Operator() platformbootstrap.Service[*gorm.DB] { return bootstrapimpl.NewOperatorBootstrap() }
