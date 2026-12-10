package impl

import (
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
)

// @Service
type Service struct {
	repository credentialrepo.Repository
}

var _ credential.Service = (*Service)(nil)

func New(repository credentialrepo.Repository) credential.Service {
	return &Service{repository: repository}
}
