package impl

import (
	"context"

	coreannotation "grovehub/libs/core/annotation"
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
func (*ProjectCatalogValidator) BatchRules() coreannotation.ValidationRules[contract.BatchInput] {
	return coreannotation.ValidationRules[contract.BatchInput]{Normalize: helpers.NormalizeBatch}
}
func (*ProjectCatalogValidator) ActivationRules() coreannotation.ValidationRules[contract.ActivationInput] {
	return coreannotation.ValidationRules[contract.ActivationInput]{Normalize: helpers.NormalizeActivation}
}
func (*ProjectCatalogValidator) EntitlementRules() coreannotation.ValidationRules[contract.EntitlementInput] {
	return coreannotation.ValidationRules[contract.EntitlementInput]{Normalize: helpers.NormalizeEntitlement}
}
func (*ProjectCatalogValidator) ProvisionRules() coreannotation.ValidationRules[contract.ProvisionInput] {
	return coreannotation.ValidationRules[contract.ProvisionInput]{Normalize: helpers.NormalizeProvision}
}
