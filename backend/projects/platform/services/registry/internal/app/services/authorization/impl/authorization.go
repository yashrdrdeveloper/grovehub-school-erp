package impl

import (
	authorizationservice "grovehub/services/registry/internal/app/services/authorization"
	"grovehub/services/registry/internal/app/services/authorization/operations/tenantstate"
	"grovehub/services/registry/internal/app/services/authorization/operations/verify"
	verifyimpl "grovehub/services/registry/internal/app/services/authorization/operations/verify/strategies/impl"
	"grovehub/services/registry/internal/app/services/authorization/readmodel"
)

// @Service
type AuthorizationService struct {
	*verify.VerifyOperation
	*tenantstate.TenantStateOperation
}

var _ authorizationservice.Service = (*AuthorizationService)(nil)

func NewAuthorizationService(model readmodel.Reader, audience string) authorizationservice.Service {
	return &AuthorizationService{VerifyOperation: verify.New(verifyimpl.New(model, audience)), TenantStateOperation: tenantstate.New(model)}
}
