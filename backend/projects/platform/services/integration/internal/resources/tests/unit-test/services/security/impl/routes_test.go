package impl_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	platformauthorization "grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	"grovehub/services/integration/internal/app/constants"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	webhook "grovehub/services/integration/internal/app/controller/webhook/restricted"
	security "grovehub/services/integration/internal/app/services/security/impl"
)

const projectID = "6f9619ff-8b86-d011-b42d-00cf4fc964ff"

type routeRegistry struct {
	called   bool
	request  platformauthorization.Request
	verified context.Context
}

func (registry *routeRegistry) Verify(ctx context.Context, request platformauthorization.Request) (context.Context, error) {
	registry.called = true
	registry.request = request
	if registry.verified != nil {
		return registry.verified, nil
	}
	return scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: request.Target, Capability: request.Capability, CallerProjectID: projectID,
		PrincipalType: scope.Workload, PrincipalID: "school", WorkloadID: "school",
	})
}

type pushVerifier struct {
	value  string
	err    error
	called bool
}

func (verifier *pushVerifier) Verify(_ context.Context, value string) error {
	verifier.called = true
	if value != verifier.value {
		return errors.New("unexpected provider credential")
	}
	return verifier.err
}

func TestOAuthCallbackRequiresExactStateAndProjectBoundWorkload(t *testing.T) {
	registry := &routeRegistry{}
	verifier := security.NewRouteVerifier(false, nil, registry, nil)
	state := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, test := range []struct {
		name  string
		query string
		allow bool
	}{
		{name: "valid", query: "code=provider-code&state=" + url.QueryEscape(state), allow: true},
		{name: "duplicate state", query: "code=provider-code&state=" + state + "&state=" + state},
		{name: "extra field", query: "code=provider-code&state=" + state + "&tenant=forged"},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry.called = false
			request := httptest.NewRequest(http.MethodGet, constants.OAuthPublicGmailCallbackPath+"?"+test.query, nil)
			request.Pattern = constants.OAuthPublicCallbackRoutePattern
			request.Header.Set("Authorization", "Bearer workload-token")
			request.Header.Set(constants.ProjectIDHeader, projectID)
			_, err := verifier.VerifyRouteWorkload(context.Background(), request, platformbootstrap.RoutePolicy{Capability: authorizationconstants.OAuthCallbackCapability})
			if (err == nil) != test.allow {
				t.Fatalf("VerifyRouteWorkload() error = %v, allow=%v", err, test.allow)
			}
			if registry.called != test.allow {
				t.Fatalf("Registry called=%v, want %v", registry.called, test.allow)
			}
			if test.allow && (registry.request.Target != (scope.Target{Level: scope.Project, ProjectID: projectID}) || registry.request.Capability != authorizationconstants.OAuthCallbackCapability) {
				t.Fatalf("Registry request = %+v", registry.request)
			}
		})
	}
}

func TestGmailWebhookKeepsProviderSignatureVerification(t *testing.T) {
	provider := &pushVerifier{value: "Bearer provider-token"}
	verifier := security.NewRouteVerifier(true, provider, nil, nil)
	request := httptest.NewRequest(http.MethodPost, constants.GmailWebhookPath, nil)
	request.Header.Set(constants.AuthorizationHeader, "Bearer provider-token")
	if _, err := verifier.VerifyWorkload(context.Background(), request); err != nil {
		t.Fatalf("valid provider webhook rejected: %v", err)
	}
	if !provider.called {
		t.Fatal("provider signature verifier was not invoked")
	}
	provider.called = false
	request = httptest.NewRequest(http.MethodPost, constants.GmailWebhookPath, nil)
	request.AddCookie(&http.Cookie{Name: "session", Value: "browser-cookie"})
	if _, err := verifier.VerifyWorkload(context.Background(), request); err == nil || provider.called {
		t.Fatal("browser cookie reached the provider verifier")
	}
}

func TestProviderAuthenticationIsExplicitAndFailClosed(t *testing.T) {
	provider := &pushVerifier{value: "Bearer provider-token"}
	verifier := security.NewRouteVerifier(true, provider, nil, nil)
	request := httptest.NewRequest(http.MethodPost, constants.GmailWebhookPath, nil)
	request.Header.Set(constants.AuthorizationHeader, "Bearer provider-token")
	ctx, err := verifier.VerifyRouteWorkload(context.Background(), request, platformbootstrap.RoutePolicy{RequireWorkload: true, RequireProvider: true})
	if err != nil || ctx == nil || !provider.called {
		t.Fatalf("explicit provider authentication failed: ctx=%v err=%v called=%v", ctx, err, provider.called)
	}
	provider.called = false
	if _, err := verifier.VerifyRouteWorkload(context.Background(), request, platformbootstrap.RoutePolicy{RequireWorkload: true}); err == nil || provider.called {
		t.Fatal("missing Registry capability silently selected provider authentication")
	}
	if _, err := verifier.VerifyRouteWorkload(context.Background(), request, platformbootstrap.RoutePolicy{RequireWorkload: true, RequireProvider: true, Capability: "registry.capability", TargetScope: "PLATFORM"}); err == nil || provider.called {
		t.Fatal("mixed provider and Registry policy was accepted")
	}
	disabled := security.NewRouteVerifier(false, provider, nil, nil)
	if _, err := disabled.VerifyRouteWorkload(context.Background(), request, platformbootstrap.RoutePolicy{RequireWorkload: true, RequireProvider: true}); err == nil {
		t.Fatal("disabled provider route did not fail closed")
	}
}

var _ webhook.PushVerifier = (*pushVerifier)(nil)
