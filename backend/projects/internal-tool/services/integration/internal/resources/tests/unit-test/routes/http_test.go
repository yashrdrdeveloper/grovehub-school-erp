package routes

import (
	"net/http"
	"testing"

	integrationroutes "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/routes"
)

type identityControllerStub struct{}

func (identityControllerStub) CreateAccount(http.ResponseWriter, *http.Request)         {}
func (identityControllerStub) GetAccount(http.ResponseWriter, *http.Request)            {}
func (identityControllerStub) SearchAccounts(http.ResponseWriter, *http.Request)        {}
func (identityControllerStub) RegisterCapabilities(http.ResponseWriter, *http.Request)  {}
func (identityControllerStub) ActivateCapabilities(http.ResponseWriter, *http.Request)  {}
func (identityControllerStub) SetEntitlement(http.ResponseWriter, *http.Request)        {}
func (identityControllerStub) ProvisionCapabilities(http.ResponseWriter, *http.Request) {}

func TestIdentityIntegrationRoutesAreRestrictedAndInternal(t *testing.T) {
	registered := integrationroutes.PlatformRoutes(integrationroutes.Controllers{Identity: identityControllerStub{}})
	want := map[string]string{
		"POST /restricted/integration/identity/accounts":                  "identity.accounts.create",
		"GET /restricted/integration/identity/accounts/{accountId}":       "identity.accounts.get",
		"POST /restricted/integration/identity/accounts/search":           "identity.accounts.search",
		"POST /restricted/integration/identity/capabilities/register":     "identity.capabilities.register",
		"POST /restricted/integration/identity/capabilities/activate":     "identity.capabilities.activate",
		"POST /restricted/integration/identity/capabilities/entitlements": "identity.capabilities.entitlements",
		"POST /restricted/integration/identity/capabilities/provision":    "identity.capabilities.provision",
	}
	if len(registered) != len(want) {
		t.Fatalf("registered %d routes, want %d", len(registered), len(want))
	}
	for _, route := range registered {
		key := route.Method + " " + route.Pattern
		capability, exists := want[key]
		if !exists || route.Access != "RESTRICTED" || route.Exposure != "INTERNAL" || route.Policy.Capability != capability || !route.Policy.RequireWorkload {
			t.Errorf("unexpected route: %+v", route)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing routes: %+v", want)
	}
}
