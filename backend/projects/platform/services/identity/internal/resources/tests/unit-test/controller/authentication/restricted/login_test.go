package controller_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grovehub/libs/platform/scope"
	"grovehub/services/identity/internal/app/controller/authentication/restricted/impl"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	auth "grovehub/services/identity/internal/app/services/authentication"
)

type loginService struct {
	auth.Service
	calls int
	input dto.Login
}

func (service *loginService) Login(_ context.Context, input dto.Login, _ string) (auth.SessionResult, error) {
	service.calls++
	service.input = input
	return auth.SessionResult{Data: dto.LoginResult{AccountID: "account-1"}, Cookies: auth.Cookies{Access: "access", Refresh: "refresh"}}, nil
}

func TestLoginUsesVerifiedProjectScopeAfterGatewayConsumesProjectHeader(t *testing.T) {
	service := &loginService{}
	controller := impl.NewWithSecretGenerator(service, &cookieManager{}, func(int) (string, error) { return "csrf", nil })
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target:     scope.Target{Level: scope.Project, ProjectID: "school-project"},
		Capability: "identity.auth.login", PrincipalType: scope.Workload,
		PrincipalID: "school-integration", WorkloadID: "school-integration",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/identity/restricted/auth/login", strings.NewReader(`{"identifier":"user@example.com","password":"valid-password"}`)).WithContext(ctx)
	recorder := httptest.NewRecorder()
	controller.Login(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if service.calls != 1 || service.input.ProjectID != "school-project" {
		t.Fatalf("login received calls=%d projectId=%q", service.calls, service.input.ProjectID)
	}
}

func TestLoginRejectsMissingVerifiedProjectScope(t *testing.T) {
	service := &loginService{}
	controller := impl.NewWithSecretGenerator(service, &cookieManager{}, func(int) (string, error) { return "csrf", nil })
	recorder := httptest.NewRecorder()
	controller.Login(recorder, httptest.NewRequest(http.MethodPost, "/identity/restricted/auth/login", strings.NewReader(`{"identifier":"user@example.com","password":"valid-password"}`)))

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("login status = %d, want 401", recorder.Code)
	}
	if service.calls != 0 {
		t.Fatal("login operation ran without verified project scope")
	}
}
