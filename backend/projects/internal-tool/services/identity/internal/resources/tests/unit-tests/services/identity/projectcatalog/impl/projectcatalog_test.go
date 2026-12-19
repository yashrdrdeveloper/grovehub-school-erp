package impl

import (
	"context"
	"reflect"
	"testing"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/adapters/integration/identity"
	catalogservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/identity/internal/app/services/identity/projectcatalog/impl"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type adapter struct {
	registered  catalogdto.RegisterContract
	activated   catalogdto.ActivateContract
	entitlement catalogdto.EntitlementContract
	provisioned catalogdto.ProvisionContract
}

var _ identityadapter.Adapter = (*adapter)(nil)

func (*adapter) CreateAccount(context.Context, accountdto.CreateContract) (accountdto.CreateResult, error) {
	return accountdto.CreateResult{}, nil
}
func (*adapter) GetAccount(context.Context, accountdto.GetRequest) (accountdto.Account, error) {
	return accountdto.Account{}, nil
}
func (*adapter) SearchAccounts(context.Context, accountdto.SearchRequest) (search.Result[accountdto.Account], error) {
	return search.Result[accountdto.Account]{}, nil
}
func (a *adapter) RegisterCapabilities(_ context.Context, input catalogdto.RegisterContract) (catalogdto.Result, error) {
	a.registered = input
	return catalogdto.Result{}, nil
}
func (a *adapter) ActivateCapabilities(_ context.Context, input catalogdto.ActivateContract) (catalogdto.ActivationResult, error) {
	a.activated = input
	return catalogdto.ActivationResult{}, nil
}
func (a *adapter) SetEntitlement(_ context.Context, input catalogdto.EntitlementContract) (catalogdto.EntitlementResult, error) {
	a.entitlement = input
	return catalogdto.EntitlementResult{}, nil
}
func (a *adapter) ProvisionCapabilities(_ context.Context, input catalogdto.ProvisionContract) (catalogdto.ProvisionResult, error) {
	a.provisioned = input
	return catalogdto.ProvisionResult{}, nil
}

func TestProjectCatalogUseCasesForwardRequests(t *testing.T) {
	integration := &adapter{}
	service := catalogservice.New(integration)
	register := catalogdto.RegisterContract{}
	activate := catalogdto.ActivateContract{}
	entitlement := catalogdto.EntitlementContract{}
	provision := catalogdto.ProvisionContract{}

	if _, err := service.Register(context.Background(), register); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Activate(context.Background(), activate); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetEntitlement(context.Background(), entitlement); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Provision(context.Background(), provision); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(integration.registered, register) || !reflect.DeepEqual(integration.activated, activate) || !reflect.DeepEqual(integration.entitlement, entitlement) || !reflect.DeepEqual(integration.provisioned, provision) {
		t.Fatal("Identity Project Catalog use cases did not forward the original requests")
	}
}
