package impl

import (
	credentialrepo "grovehub/services/identity/internal/app/repository/passwordcredential"
	credential "grovehub/services/identity/internal/app/services/credential"
	"grovehub/services/identity/internal/app/services/credential/operations/replace"
	replaceimpl "grovehub/services/identity/internal/app/services/credential/operations/replace/impl"
	set "grovehub/services/identity/internal/app/services/credential/operations/set"
	setimpl "grovehub/services/identity/internal/app/services/credential/operations/set/impl"
	verify "grovehub/services/identity/internal/app/services/credential/operations/verify"
	verifyimpl "grovehub/services/identity/internal/app/services/credential/operations/verify/impl"
)

// @Service
type Service struct {
	set.SetOperation
	replace.ReplaceOperation
	verify.VerifyOperation
}

var _ credential.Service = (*Service)(nil)

func New(repository credentialrepo.Repository) credential.Service {
	return &Service{SetOperation: setimpl.New(repository), ReplaceOperation: replaceimpl.New(repository), VerifyOperation: verifyimpl.New(repository)}
}
