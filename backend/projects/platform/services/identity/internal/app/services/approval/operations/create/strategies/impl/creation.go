package impl

import (
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/create/strategies"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Strategy
type Creation struct {
	repository repo.Repository
	authorizer authorization.Service
}

var _ strategies.Creation = (*Creation)(nil)

func New(repository repo.Repository, authorizer authorization.Service) strategies.Creation {
	return &Creation{repository: repository, authorizer: authorizer}
}
