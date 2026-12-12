package impl

import (
	authorizationservice "grovehub/services/registry/internal/app/services/authorization"
	"grovehub/services/registry/internal/app/services/authorization/operations/tenantstate"
	tenantstateoperationimpl "grovehub/services/registry/internal/app/services/authorization/operations/tenantstate/impl"
	"grovehub/services/registry/internal/app/services/authorization/operations/verify"
	verifyoperationimpl "grovehub/services/registry/internal/app/services/authorization/operations/verify/impl"
	verifyimpl "grovehub/services/registry/internal/app/services/authorization/operations/verify/strategies/impl"
	"grovehub/services/registry/internal/app/services/authorization/readmodel"
)

// @Service
type AuthorizationService struct {
	verify.VerifyOperation
	tenantstate.TenantStateOperation
}

var _ authorizationservice.Service = (*AuthorizationService)(nil)

func NewAuthorizationService(model readmodel.Reader, audience string) authorizationservice.Service {
	return &AuthorizationService{VerifyOperation: verifyoperationimpl.New(verifyimpl.New(model, audience)), TenantStateOperation: tenantstateoperationimpl.New(model)}
}
