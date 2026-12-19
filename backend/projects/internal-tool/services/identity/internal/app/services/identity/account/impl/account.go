package impl

import (
	"context"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/adapters/integration/identity"
	accountservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/account"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
)

type service struct{ integration identityadapter.Adapter }

var _ accountservice.Service = (*service)(nil)

func New(integration identityadapter.Adapter) accountservice.Service {
	return &service{integration: integration}
}

func (s *service) Create(ctx context.Context, input accountdto.CreateContract) (accountdto.CreateResult, error) {
	return s.integration.CreateAccount(ctx, input)
}

func (s *service) Get(ctx context.Context, input accountdto.GetRequest) (accountdto.Account, error) {
	return s.integration.GetAccount(ctx, input)
}

func (s *service) Search(ctx context.Context, input accountdto.SearchRequest) (search.Result[accountdto.Account], error) {
	return s.integration.SearchAccounts(ctx, input)
}
