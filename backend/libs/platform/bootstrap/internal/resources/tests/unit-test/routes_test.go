package bootstrap_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"grovehub/libs/platform/bootstrap"
)

type nilRouteHandler struct{}

func (*nilRouteHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

func validRoute(method, pattern string) bootstrap.Route {
	return bootstrap.Route{
		Service: "route-test", Method: method, Pattern: pattern,
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		Access:  bootstrap.Public, Exposure: bootstrap.External,
	}
}

func TestValidateRoutesRejectsTypedNilHandler(t *testing.T) {
	route := validRoute(http.MethodGet, "/items")
	var handler *nilRouteHandler
	route.Handler = handler
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); !errors.Is(err, bootstrap.ErrMissingRoute) {
		t.Fatalf("typed nil handler error = %v", err)
	}
}

func TestValidateRoutesDetectsServeMuxConflictsAndPermitsSpecificOverlap(t *testing.T) {
	t.Run("conflicting wildcards", func(t *testing.T) {
		routes := bootstrap.Routes{validRoute(http.MethodGet, "/items/{id}"), validRoute(http.MethodGet, "/items/{name}")}
		if err := bootstrap.ValidateRoutes(routes); !errors.Is(err, bootstrap.ErrDuplicateRoute) {
			t.Fatalf("conflicting wildcard error = %v", err)
		}
	})
	t.Run("static route is more specific", func(t *testing.T) {
		routes := bootstrap.Routes{validRoute(http.MethodGet, "/items/{id}"), validRoute(http.MethodGet, "/items/fixed")}
		if err := bootstrap.ValidateRoutes(routes); err != nil {
			t.Fatalf("unambiguous static/wildcard overlap rejected: %v", err)
		}
	})
	t.Run("cross exposure conflict", func(t *testing.T) {
		first := validRoute(http.MethodGet, "/items/{id}")
		second := validRoute(http.MethodGet, "/items/{name}")
		second.Service, second.Exposure = "internal-test", bootstrap.Internal
		if err := bootstrap.ValidateRoutes(bootstrap.Routes{first, second}); !errors.Is(err, bootstrap.ErrDuplicateRoute) {
			t.Fatalf("cross-exposure conflict error = %v", err)
		}
	})
}

func TestValidateRoutesRejectsInvalidMethodAndPolicyCombination(t *testing.T) {
	route := validRoute("GET method", "/items")
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); !errors.Is(err, bootstrap.ErrMissingRoute) {
		t.Fatalf("invalid method error = %v", err)
	}
	route = validRoute(http.MethodPost, "/items")
	route.Policy.RequireActor = true
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); !errors.Is(err, bootstrap.ErrMissingRoute) {
		t.Fatalf("public actor policy error = %v", err)
	}
	route = validRoute(http.MethodPost, "/items/restricted")
	route.Access, route.Exposure = bootstrap.Restricted, bootstrap.Internal
	route.Policy.RequireCSRF = true
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); !errors.Is(err, bootstrap.ErrMissingRoute) {
		t.Fatalf("restricted browser CSRF policy error = %v", err)
	}
}

type routeRuntime struct{ routes bootstrap.Routes }

func (r routeRuntime) Routes() bootstrap.Routes                   { return r.routes }
func (routeRuntime) Start(context.Context, context.Context) error { return nil }
func (routeRuntime) Ready(context.Context) error                  { return nil }
func (routeRuntime) Close(context.Context) error                  { return nil }

func TestValidateRoutesFailsClosedWithoutOwnerVerifier(t *testing.T) {
	route := bootstrap.Route{
		Service: "new-owner", Method: http.MethodPost, Pattern: "/new-owner/restricted/resource",
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		Access:  bootstrap.Restricted, Exposure: bootstrap.Internal,
		Policy: bootstrap.RoutePolicy{Capability: "new-owner.resource.write", TargetScope: "PLATFORM", RequireWorkload: true},
	}
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); err == nil {
		t.Fatal("workload route without its owner's verifier was accepted")
	}
	route.WorkloadVerifier = func(ctx context.Context, request *http.Request, _ bootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); err != nil {
		t.Fatalf("owner-supplied generic verifier rejected: %v", err)
	}
}

func TestCollectCapabilitiesUsesOwnerRouteMetadata(t *testing.T) {
	runtimes := []bootstrap.Runtime{routeRuntime{routes: bootstrap.Routes{
		{Service: "new-owner", Method: http.MethodGet, Pattern: "/new-owner/protected/item", Access: bootstrap.Protected, Exposure: bootstrap.External,
			Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
			Policy:  bootstrap.RoutePolicy{Capability: "new-owner.item.read", TargetScope: "TENANT", RequireActor: true}},
	}}}
	definitions, err := bootstrap.CollectCapabilities(runtimes)
	if err != nil || len(definitions) != 1 || definitions[0] != (bootstrap.CapabilityDefinition{Code: "new-owner.item.read", Scope: "TENANT"}) {
		t.Fatalf("unexpected owner capability collection: %#v, %v", definitions, err)
	}
}
