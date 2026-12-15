package approval

import (
	"grovehub/libs/core/utils"
	mapperimpl "grovehub/services/identity/internal/app/mappers/approval/impl"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval"
	readbootstrap "grovehub/services/identity/internal/app/services/approval/operations/read/bootstrap"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	authrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

func NewReader(reader repo.Reader, repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository) (approval.Reader, error) {
	if utils.IsNull(reader) || utils.IsNull(repository) || utils.IsNull(locker) || utils.IsNull(snapshots) {
		return nil, authorization.ErrUnavailable
	}
	return readbootstrap.New(reader, repository, locker, snapshots, mapperimpl.New()), nil
}
