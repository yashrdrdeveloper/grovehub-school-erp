package impl

import (
	"context"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity"
	catalogservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/projectcatalog"
	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type service struct{ platform identityadapter.Adapter }

var _ catalogservice.Service = (*service)(nil)

func New(platform identityadapter.Adapter) catalogservice.Service {
	return &service{platform: platform}
}

func (s *service) Register(ctx context.Context, input catalogdto.RegisterContract) (catalogdto.Result, error) {
	return s.platform.RegisterCapabilities(ctx, input.RequestBody)
}

func (s *service) Activate(ctx context.Context, input catalogdto.ActivateContract) (catalogdto.ActivationResult, error) {
	return s.platform.ActivateCapabilities(ctx, input.RequestBody)
}

func (s *service) SetEntitlement(ctx context.Context, input catalogdto.EntitlementContract) (catalogdto.EntitlementResult, error) {
	return s.platform.SetEntitlement(ctx, input.RequestBody)
}

func (s *service) Provision(ctx context.Context, input catalogdto.ProvisionContract) (catalogdto.ProvisionResult, error) {
	return s.platform.ProvisionCapabilities(ctx, input.RequestBody)
}
