package impl

import (
	"context"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/adapters/integration/identity"
	catalogservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/projectcatalog"
	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type service struct{ integration identityadapter.Adapter }

var _ catalogservice.Service = (*service)(nil)

func New(integration identityadapter.Adapter) catalogservice.Service {
	return &service{integration: integration}
}

func (s *service) Register(ctx context.Context, input catalogdto.RegisterContract) (catalogdto.Result, error) {
	return s.integration.RegisterCapabilities(ctx, input)
}

func (s *service) Activate(ctx context.Context, input catalogdto.ActivateContract) (catalogdto.ActivationResult, error) {
	return s.integration.ActivateCapabilities(ctx, input)
}

func (s *service) SetEntitlement(ctx context.Context, input catalogdto.EntitlementContract) (catalogdto.EntitlementResult, error) {
	return s.integration.SetEntitlement(ctx, input)
}

func (s *service) Provision(ctx context.Context, input catalogdto.ProvisionContract) (catalogdto.ProvisionResult, error) {
	return s.integration.ProvisionCapabilities(ctx, input)
}
