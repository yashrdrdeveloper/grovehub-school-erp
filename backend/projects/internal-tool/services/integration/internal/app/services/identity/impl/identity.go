package impl

import (
	"context"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/adapters/platform/identity"
	identityservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/services/identity"
	"grovehub/libs/core/search"
	account "grovehub/services/identity/client/account/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog"
)

type service struct{ platform identityadapter.Adapter }

var _ identityservice.Service = (*service)(nil)

func New(platform identityadapter.Adapter) identityservice.Service {
	return &service{platform: platform}
}

func (s *service) CreateAccount(ctx context.Context, input account.CreateContract) (account.CreateResult, error) {
	return s.platform.CreateAccount(ctx, input)
}

func (s *service) GetAccount(ctx context.Context, input account.GetRequest) (account.Account, error) {
	return s.platform.GetAccount(ctx, input)
}
func (s *service) SearchAccounts(ctx context.Context, input account.SearchRequest) (search.Result[account.Account], error) {
	return s.platform.SearchAccounts(ctx, input)
}
func (s *service) RegisterCapabilities(ctx context.Context, input projectcatalog.Request) (projectcatalog.Result, error) {
	return s.platform.RegisterCapabilities(ctx, input)
}
func (s *service) ActivateCapabilities(ctx context.Context, input projectcatalog.ActivationRequest) (projectcatalog.ActivationResult, error) {
	return s.platform.ActivateCapabilities(ctx, input)
}
func (s *service) SetEntitlement(ctx context.Context, input projectcatalog.EntitlementRequest) (projectcatalog.EntitlementResult, error) {
	return s.platform.SetEntitlement(ctx, input)
}
func (s *service) ProvisionCapabilities(ctx context.Context, input projectcatalog.ProvisionRequest) (projectcatalog.ProvisionResult, error) {
	return s.platform.ProvisionCapabilities(ctx, input)
}
