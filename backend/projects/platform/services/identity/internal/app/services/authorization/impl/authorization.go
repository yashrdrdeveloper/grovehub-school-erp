package impl

import (
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Service struct {
	repository authorizationrepo.Repository
}

var _ authorization.Service = (*Service)(nil)

func New(repository authorizationrepo.Repository) authorization.Service {
	return &Service{repository: repository}
}
