package impl

import (
	"context"
	"reflect"
	"testing"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity"
	accountservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/account/impl"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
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
func (*adapter) RegisterCapabilities(context.Context, catalogdto.Request) (catalogdto.Result, error) {
	return catalogdto.Result{}, nil
}
func (*adapter) ActivateCapabilities(context.Context, catalogdto.ActivationRequest) (catalogdto.ActivationResult, error) {
	return catalogdto.ActivationResult{}, nil
}
func (*adapter) SetEntitlement(context.Context, catalogdto.EntitlementRequest) (catalogdto.EntitlementResult, error) {
	return catalogdto.EntitlementResult{}, nil
}
func (*adapter) ProvisionCapabilities(context.Context, catalogdto.ProvisionRequest) (catalogdto.ProvisionResult, error) {
	return catalogdto.ProvisionResult{}, nil
}

func TestAccountUseCasesForwardRequests(t *testing.T) {
	platform := &adapter{}
	service := accountservice.New(platform)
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
	if !reflect.DeepEqual(platform.created, create) || !reflect.DeepEqual(platform.got, get) || !reflect.DeepEqual(platform.searched, search) {
		t.Fatal("Account operations did not forward the original requests")
	}
}
