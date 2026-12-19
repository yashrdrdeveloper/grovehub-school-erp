package routes

import (
	"net/http"
	"testing"

	auditroutes "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/integration/internal/app/routes"
)

type auditControllerStub struct{}

func (auditControllerStub) SearchActivity(http.ResponseWriter, *http.Request)          {}
func (auditControllerStub) WriteProjectActivity(http.ResponseWriter, *http.Request)    {}
func (auditControllerStub) SearchProjectActivities(http.ResponseWriter, *http.Request) {}
func (auditControllerStub) WriteReceipt(http.ResponseWriter, *http.Request)            {}
func (auditControllerStub) GetReceipt(http.ResponseWriter, *http.Request)              {}
func (auditControllerStub) SearchReceipts(http.ResponseWriter, *http.Request)          {}

type identityAccountControllerStub struct{}

func (identityAccountControllerStub) Create(http.ResponseWriter, *http.Request) {}
func (identityAccountControllerStub) Get(http.ResponseWriter, *http.Request)    {}
func (identityAccountControllerStub) Search(http.ResponseWriter, *http.Request) {}

type identityCatalogControllerStub struct{}

func (identityCatalogControllerStub) Register(http.ResponseWriter, *http.Request)       {}
func (identityCatalogControllerStub) Activate(http.ResponseWriter, *http.Request)       {}
func (identityCatalogControllerStub) SetEntitlement(http.ResponseWriter, *http.Request) {}
func (identityCatalogControllerStub) Provision(http.ResponseWriter, *http.Request)      {}

type registryControllerStub struct{}

func (registryControllerStub) GetProject(http.ResponseWriter, *http.Request)          {}
func (registryControllerStub) ChangeProjectStatus(http.ResponseWriter, *http.Request) {}
func (registryControllerStub) GetTenant(http.ResponseWriter, *http.Request)           {}
func (registryControllerStub) CreateTenant(http.ResponseWriter, *http.Request)        {}
func (registryControllerStub) ChangeTenantStatus(http.ResponseWriter, *http.Request)  {}

func TestPlatformRoutesKeepAllIntegrationOperationsRestricted(t *testing.T) {
	registered := auditroutes.PlatformRoutes(auditroutes.Controllers{
		Audit:           auditControllerStub{},
		IdentityAccount: identityAccountControllerStub{}, IdentityProjectCatalog: identityCatalogControllerStub{},
		Registry: registryControllerStub{},
	})
	want := map[string]string{
		"POST /restricted/integration/audit/search":                                                                 "audit.search",
		"POST /restricted/integration/audit/projects/{projectId}/activities":                                        "audit.project-activity.write",
		"POST /restricted/integration/audit/projects/{projectId}/activities/search":                                 "audit.project-activity.read",
		"POST /restricted/integration/audit/projects/{projectId}/tenants/{tenantId}/mutation-receipts":              "audit.receipt.write",
		"GET /restricted/integration/audit/projects/{projectId}/tenants/{tenantId}/mutation-receipts/{executionId}": "audit.receipt.read",
		"POST /restricted/integration/audit/projects/{projectId}/tenants/{tenantId}/mutation-receipts/search":       "audit.receipt.read",
		"GET /restricted/integration/identity/accounts/{accountId}":                                                 "identity.accounts.get",
		"POST /restricted/integration/identity/accounts":                                                            "identity.accounts.create",
		"POST /restricted/integration/identity/accounts/search":                                                     "identity.accounts.search",
		"POST /restricted/integration/identity/capabilities/register":                                               "identity.capabilities.register",
		"POST /restricted/integration/identity/capabilities/activate":                                               "identity.capabilities.activate",
		"POST /restricted/integration/identity/capabilities/entitlements":                                           "identity.capabilities.entitlements",
		"POST /restricted/integration/identity/capabilities/provision":                                              "identity.capabilities.provision",
		"GET /restricted/integration/registry/projects/{projectId}":                                                 "registry.project.read",
		"PATCH /restricted/integration/registry/projects/{projectId}/status":                                        "registry.project.status",
		"GET /restricted/integration/registry/projects/{projectId}/tenants/{tenantId}":                              "registry.tenant.read",
		"POST /restricted/integration/registry/projects/{projectId}/tenants":                                        "registry.tenant.create",
		"PATCH /restricted/integration/registry/projects/{projectId}/tenants/{tenantId}/status":                     "registry.tenant.status",
	}
	if len(registered) != len(want) {
		t.Fatalf("registered %d routes, want %d", len(registered), len(want))
	}
	for _, route := range registered {
		key := route.Method + " " + route.Pattern
		capability, exists := want[key]
		if !exists || route.Access != "RESTRICTED" || route.Exposure != "INTERNAL" || route.Policy.Capability != capability || !route.Policy.RequireWorkload {
			t.Errorf("unexpected route descriptor: %+v", route)
		}
		delete(want, key)
	}
	if len(want) > 0 {
		t.Fatalf("missing Integration routes: %+v", want)
	}
}
