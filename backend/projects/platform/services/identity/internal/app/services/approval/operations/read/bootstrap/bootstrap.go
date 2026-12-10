package bootstrap

import (
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval"
	readerimpl "grovehub/services/identity/internal/app/services/approval/operations/read/impl"
	countimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/count/impl"
	detailimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/detail/impl"
	searchimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/search/impl"
	visibilityimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/visibility/impl"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	validatorimpl "grovehub/services/identity/internal/app/validators/approval/impl"
)

// New shares one authoritative visibility runner across all read operations.
func New(reader repo.Reader, repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository, mapper approvalmapper.Mapper) approval.Reader {
	runner := visibilityimpl.New(repository, locker, snapshots)
	validation := validatorimpl.New()
	return readerimpl.New(
		detailimpl.New(reader, runner, mapper, validation),
		searchimpl.New(reader, runner, validation),
		countimpl.New(reader, runner),
	)
}
