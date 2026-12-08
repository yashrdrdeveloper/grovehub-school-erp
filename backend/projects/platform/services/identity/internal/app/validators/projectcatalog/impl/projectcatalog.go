package impl

import (
	"context"

	"grovehub/services/identity/client/projectcatalog"
	contract "grovehub/services/identity/internal/app/validators/projectcatalog"
	"grovehub/services/identity/internal/app/validators/projectcatalog/helpers"
)

// @Validator
type ProjectCatalogValidator struct{}

var _ contract.Validator = (*ProjectCatalogValidator)(nil)

func NewProjectCatalogValidator() contract.Validator { return &ProjectCatalogValidator{} }

func (*ProjectCatalogValidator) Owner(ctx context.Context) (string, error) { return helpers.Owner(ctx) }
func (*ProjectCatalogValidator) OwnerFor(ctx context.Context, capability string) (string, error) {
	return helpers.OwnerFor(ctx, capability)
}
func (*ProjectCatalogValidator) Batch(projectID string, request projectcatalog.Request) (projectcatalog.Request, error) {
	return helpers.Batch(projectID, request)
}
func (*ProjectCatalogValidator) Activation(projectID string, request projectcatalog.ActivationRequest) (projectcatalog.ActivationRequest, error) {
	return helpers.Activation(projectID, request)
}
func (*ProjectCatalogValidator) Entitlement(projectID string, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementRequest, error) {
	return helpers.Entitlement(projectID, request)
}
func (*ProjectCatalogValidator) Provision(projectID string, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionRequest, error) {
	return helpers.Provision(projectID, request)
}
