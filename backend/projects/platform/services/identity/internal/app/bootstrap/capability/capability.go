package capability

import (
	"grovehub/services/identity/internal/app/repository/authority"
	repo "grovehub/services/identity/internal/app/repository/capability"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/capability"
	capabilityimpl "grovehub/services/identity/internal/app/services/capability/impl"
	catalogimpl "grovehub/services/identity/internal/app/services/capability/operations/catalog/impl"
	"grovehub/services/identity/internal/app/services/capability/operations/discover"
	discoverimpl "grovehub/services/identity/internal/app/services/capability/operations/discover/impl"
)

func New(reader repo.Reader, locker authority.Locker, authorizer authorization.Service, gate discover.Gate) capability.Service {
	return capabilityimpl.New(discoverimpl.New(gate, locker, authorizer), catalogimpl.New(reader, locker, authorizer))
}
