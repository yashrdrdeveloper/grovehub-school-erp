package impl_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	coregateway "grovehub/libs/core/gateway"
	"grovehub/libs/platform/authorization"
	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/session"
	identity "grovehub/services/integration/internal/app/accessor/identity/impl"
	security "grovehub/services/integration/internal/app/services/security/impl"
)

type verifier struct{}

func (*verifier) Verify(context.Context, authorization.Request) (context.Context, error) {
	panic("unexpected authorization")
}

type actor struct{}

func (*actor) VerifyAccess(context.Context, string) (session.Principal, error) {
	panic("unexpected identity verification")
}

func TestDeferredIdentityFailsClosed(t *testing.T) {
	var missing *actor
	for _, resolve := range []func() session.AccessVerifier{nil, func() session.AccessVerifier { return nil }, func() session.AccessVerifier { return missing }} {
		route := security.NewRouteVerifier(false, nil, &verifier{}, identity.New(resolve))
		req := httptest.NewRequest("GET", "/restricted", nil)
		_, err := route.VerifyRouteWorkload(context.Background(), req, platformbootstrap.RoutePolicy{Capability: "integration.test", RequireActor: true})
		if !errors.Is(err, coregateway.ErrWorkloadDenied) {
			t.Fatalf("expected denial, got %v", err)
		}
	}
}
