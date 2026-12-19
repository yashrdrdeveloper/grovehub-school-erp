package impl

import (
	"context"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity"
	accountservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/account"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
)

type service struct{ platform identityadapter.Adapter }

var _ accountservice.Service = (*service)(nil)

func New(platform identityadapter.Adapter) accountservice.Service {
	return &service{platform: platform}
}

func (s *service) Create(ctx context.Context, input accountdto.CreateContract) (accountdto.CreateResult, error) {
	return s.platform.CreateAccount(ctx, input)
}

func (s *service) Get(ctx context.Context, input accountdto.GetRequest) (accountdto.Account, error) {
	return s.platform.GetAccount(ctx, input)
}

func (s *service) Search(ctx context.Context, input accountdto.SearchRequest) (search.Result[accountdto.Account], error) {
	return s.platform.SearchAccounts(ctx, input)
}
