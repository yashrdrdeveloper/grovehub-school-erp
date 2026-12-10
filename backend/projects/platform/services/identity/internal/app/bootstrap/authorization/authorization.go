package authorization

import (
	"grovehub/services/identity/internal/app/services/authorization"
	authorizationimpl "grovehub/services/identity/internal/app/services/authorization/impl"
	effectiveimpl "grovehub/services/identity/internal/app/services/authorization/operations/effective/impl"
	requireimpl "grovehub/services/identity/internal/app/services/authorization/operations/require/impl"
	snapshotimpl "grovehub/services/identity/internal/app/services/authorization/operations/snapshot/impl"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

// New composes both permission operations with the same authoritative loader.
func New(repository authorizationrepo.Repository) authorization.Service {
	loader := snapshotimpl.New(repository)
	return authorizationimpl.New(requireimpl.New(loader), effectiveimpl.New(loader))
}
