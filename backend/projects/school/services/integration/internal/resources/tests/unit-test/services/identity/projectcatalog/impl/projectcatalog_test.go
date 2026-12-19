package impl

import (
	"context"
	"reflect"
	"testing"

	identityadapter "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/adapters/platform/identity"
	catalogservice "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/services/identity/projectcatalog/impl"
	"grovehub/libs/core/search"
	accountdto "grovehub/services/identity/client/account/dto"
	catalogdto "grovehub/services/identity/client/projectcatalog/dto"
)

type adapter struct {
	registered  catalogdto.Request
	activated   catalogdto.ActivationRequest
	entitlement catalogdto.EntitlementRequest
	provisioned catalogdto.ProvisionRequest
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
func (a *adapter) RegisterCapabilities(_ context.Context, input catalogdto.Request) (catalogdto.Result, error) {
	a.registered = input
	return catalogdto.Result{}, nil
}
func (a *adapter) ActivateCapabilities(_ context.Context, input catalogdto.ActivationRequest) (catalogdto.ActivationResult, error) {
	a.activated = input
	return catalogdto.ActivationResult{}, nil
}
func (a *adapter) SetEntitlement(_ context.Context, input catalogdto.EntitlementRequest) (catalogdto.EntitlementResult, error) {
	a.entitlement = input
	return catalogdto.EntitlementResult{}, nil
}
func (a *adapter) ProvisionCapabilities(_ context.Context, input catalogdto.ProvisionRequest) (catalogdto.ProvisionResult, error) {
	a.provisioned = input
	return catalogdto.ProvisionResult{}, nil
}

func TestProjectCatalogUseCasesForwardRequestBodies(t *testing.T) {
	platform := &adapter{}
	service := catalogservice.New(platform)
	register := catalogdto.RegisterContract{RequestBody: catalogdto.Request{Features: []catalogdto.Feature{{Code: "attendance"}}}}
	activate := catalogdto.ActivateContract{RequestBody: catalogdto.ActivationRequest{Features: []string{"attendance"}}}
	entitlement := catalogdto.EntitlementContract{RequestBody: catalogdto.EntitlementRequest{TenantID: "tenant-1", FeatureCode: "attendance"}}
	provision := catalogdto.ProvisionContract{RequestBody: catalogdto.ProvisionRequest{TenantID: "tenant-1", AccountID: "account-1", Permissions: []string{"attendance.read"}}}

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
	if !reflect.DeepEqual(platform.registered, register.RequestBody) || !reflect.DeepEqual(platform.activated, activate.RequestBody) || !reflect.DeepEqual(platform.entitlement, entitlement.RequestBody) || !reflect.DeepEqual(platform.provisioned, provision.RequestBody) {
		t.Fatal("Project Catalog operations did not forward the decoded request bodies")
	}
}
