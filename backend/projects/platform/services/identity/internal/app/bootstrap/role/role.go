package role

import (
	"grovehub/services/identity/internal/app/events/producers/rolemetadata"
	mapperimpl "grovehub/services/identity/internal/app/mappers/role/impl"
	"grovehub/services/identity/internal/app/repository/authority"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role"
	roleimpl "grovehub/services/identity/internal/app/services/role/impl"
	metadataimpl "grovehub/services/identity/internal/app/services/role/operations/metadata/impl"
	permissionimpl "grovehub/services/identity/internal/app/services/role/operations/permissions/impl"
	readimpl "grovehub/services/identity/internal/app/services/role/operations/read/impl"
	validatorimpl "grovehub/services/identity/internal/app/validators/role/impl"
)

type Dependencies struct {
	Repository rolerepo.Repository
	Authorizer authorization.Service
	Locker     authority.Locker
	Inspector  rolerepo.DraftInspector
	Recorder   rolemetadata.Recorder
}

// New composes the role service. Metadata operations always require the
// authority locker, draft inspector and audit recorder.
func New(input Dependencies) role.Service {
	mapper := mapperimpl.New()
	validator := validatorimpl.NewRoleValidator()
	return roleimpl.New(
		metadataimpl.New(input.Repository, input.Authorizer, input.Locker, input.Inspector, input.Recorder, mapper, validator),
		readimpl.New(input.Repository, input.Authorizer, mapper, validator),
		permissionimpl.New(input.Repository, input.Authorizer, validator),
	)
}
