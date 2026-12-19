package impl

import (
	"context"
	"reflect"
	"testing"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/adapters/integration/identity"
	accountservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/account/impl"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
	projectcatalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type adapter struct {
	created  accountdto.CreateContract
	got      accountdto.GetRequest
	searched accountdto.SearchRequest
}

var _ identityadapter.Adapter = (*adapter)(nil)

func (a *adapter) CreateAccount(_ context.Context, input accountdto.CreateContract) (accountdto.CreateResult, error) {
	a.created = input
	return accountdto.CreateResult{}, nil
}

func (a *adapter) GetAccount(_ context.Context, input accountdto.GetRequest) (accountdto.Account, error) {
	a.got = input
	return accountdto.Account{}, nil
}

func (a *adapter) SearchAccounts(_ context.Context, input accountdto.SearchRequest) (search.Result[accountdto.Account], error) {
	a.searched = input
	return search.Result[accountdto.Account]{}, nil
}

func (*adapter) RegisterCapabilities(context.Context, projectcatalogdto.RegisterContract) (projectcatalogdto.Result, error) {
	return projectcatalogdto.Result{}, nil
}
func (*adapter) ActivateCapabilities(context.Context, projectcatalogdto.ActivateContract) (projectcatalogdto.ActivationResult, error) {
	return projectcatalogdto.ActivationResult{}, nil
}
func (*adapter) SetEntitlement(context.Context, projectcatalogdto.EntitlementContract) (projectcatalogdto.EntitlementResult, error) {
	return projectcatalogdto.EntitlementResult{}, nil
}
func (*adapter) ProvisionCapabilities(context.Context, projectcatalogdto.ProvisionContract) (projectcatalogdto.ProvisionResult, error) {
	return projectcatalogdto.ProvisionResult{}, nil
}

func TestAccountUseCasesForwardRequests(t *testing.T) {
	integration := &adapter{}
	service := accountservice.New(integration)
	create := accountdto.CreateContract{}
	get := accountdto.GetRequest{}
	search := accountdto.SearchRequest{}

	if _, err := service.Create(context.Background(), create); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Get(context.Background(), get); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Search(context.Background(), search); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(integration.created, create) || !reflect.DeepEqual(integration.got, get) || !reflect.DeepEqual(integration.searched, search) {
		t.Fatal("Identity Account use cases did not forward the original requests")
	}
}
