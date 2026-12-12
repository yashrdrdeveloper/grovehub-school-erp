package strategies

import (
	"context"

	corepipeline "grovehub/libs/core/pipeline"
	"grovehub/services/identity/internal/app/services/rbacprovision"
	"grovehub/services/identity/internal/app/services/rbacprovision/operations/provision/flows"
)

// @Strategy
type ProvisionStrategy interface {
	ValidateDependencies() error
	Lock(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	RequireUnprovisioned(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	RegisterCatalog(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	ResolvePermissions(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	CreateRole(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	AssignAdministrators(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	VerifyAdministrators(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
	WriteReceipt(context.Context, *flows.Provision) corepipeline.Outcome[rbacprovision.Result]
}
