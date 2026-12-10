package impl

import (
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/operations/replace"
	"grovehub/services/identity/internal/app/services/credential/operations/set"
	"grovehub/services/identity/internal/app/services/credential/operations/verify"
)

// @Service
type Service struct {
	*set.SetOperation
	*replace.ReplaceOperation
	*verify.VerifyOperation
}

var _ credential.Service = (*Service)(nil)

func New(repository credentialrepo.Repository) credential.Service {
	return &Service{SetOperation: set.New(repository), ReplaceOperation: replace.New(repository), VerifyOperation: verify.New(repository)}
}
