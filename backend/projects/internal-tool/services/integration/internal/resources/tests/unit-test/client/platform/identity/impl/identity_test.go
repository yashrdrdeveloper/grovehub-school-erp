package impl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	identityimpl "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/services/integration/internal/app/client/platform/identity/impl"
	account "grovehub/services/identity/client/account/dto"
	projectcatalog "grovehub/services/identity/client/projectcatalog/dto"
)

func TestIdentityClientCallsEveryPublishedIntegrationOperation(t *testing.T) {
	want := map[string]bool{
		"POST /identity/restricted/accounts":                  false,
		"GET /identity/restricted/accounts/account-1":         false,
		"POST /identity/restricted/accounts/search":           false,
		"POST /identity/restricted/capabilities/register":     false,
		"POST /identity/restricted/capabilities/activate":     false,
		"POST /identity/restricted/capabilities/entitlements": false,
		"POST /identity/restricted/capabilities/provision":    false,
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		key := request.Method + " " + request.URL.Path
		if _, ok := want[key]; !ok {
			t.Errorf("unexpected Identity request %s", key)
		} else {
			want[key] = true
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer server.Close()
	client, err := identityimpl.New(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := client.CreateAccount(ctx, account.CreateContract{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetAccount(ctx, account.GetRequest{Params: account.ByID{AccountID: "account-1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SearchAccounts(ctx, account.SearchRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.RegisterCapabilities(ctx, projectcatalog.Request{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ActivateCapabilities(ctx, projectcatalog.ActivationRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SetEntitlement(ctx, projectcatalog.EntitlementRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ProvisionCapabilities(ctx, projectcatalog.ProvisionRequest{}); err != nil {
		t.Fatal(err)
	}
	for path, called := range want {
		if !called {
			t.Errorf("Identity request %s was not made", path)
		}
	}
}
