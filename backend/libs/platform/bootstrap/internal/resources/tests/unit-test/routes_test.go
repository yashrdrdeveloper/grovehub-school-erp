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

func TestValidateRoutesDistinguishesProviderAndRegistryWorkloadAuthentication(t *testing.T) {
	verifier := func(ctx context.Context, _ *http.Request, _ bootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	provider := bootstrap.Route{
		Service: "integration", Method: http.MethodPost, Pattern: "/integrations/restricted/webhooks/provider",
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), Access: bootstrap.Restricted, Exposure: bootstrap.Internal,
		Policy: bootstrap.RoutePolicy{RequireWorkload: true, RequireProvider: true}, WorkloadVerifier: verifier,
	}
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{provider}); err != nil {
		t.Fatalf("provider-authenticated route rejected: %v", err)
	}

	t.Run("provider without verifier", func(t *testing.T) {
		missing := provider
		missing.WorkloadVerifier = nil
		if err := bootstrap.ValidateRoutes(bootstrap.Routes{missing}); err == nil {
			t.Fatal("provider route without owner verifier was accepted")
		}
	})
	t.Run("provider mixed with registry policy", func(t *testing.T) {
		mixed := provider
		mixed.Policy.Capability = "provider.read"
		mixed.Policy.TargetScope = "PLATFORM"
		if err := bootstrap.ValidateRoutes(bootstrap.Routes{mixed}); err == nil {
			t.Fatal("mixed provider and Registry authorization policy was accepted")
		}
	})
	t.Run("Registry workload without capability", func(t *testing.T) {
		registry := provider
		registry.Pattern = "/registry/restricted/resource"
		registry.Service = "registry"
		registry.Policy.RequireProvider = false
		if err := bootstrap.ValidateRoutes(bootstrap.Routes{registry}); err == nil {
			t.Fatal("Registry workload without capability was accepted")
		}
	})
	t.Run("Registry workload without target scope", func(t *testing.T) {
		registry := provider
		registry.Pattern = "/registry/restricted/resource"
		registry.Service = "registry"
		registry.Policy = bootstrap.RoutePolicy{Capability: "registry.resource.read", RequireWorkload: true}
		if err := bootstrap.ValidateRoutes(bootstrap.Routes{registry}); err == nil {
			t.Fatal("Registry workload without target scope was accepted")
		}
	})
}

func TestValidateRoutesAcceptsRestrictedDelegatedControllerWithoutExternalAlias(t *testing.T) {
	route := validRoute(http.MethodPost, "/identity/restricted/accounts/{projectId}")
	route.Service, route.Access, route.Exposure = "identity", bootstrap.Restricted, bootstrap.Internal
	route.Policy = bootstrap.RoutePolicy{
		Capability: "identity.account.write", TargetScope: "PROJECT", TargetProjectSource: "projectId",
		RequireActor: true, RequireWorkload: true,
		AuthorizationRoute: "POST /identity/protected/accounts/{projectId}",
	}
	route.WorkloadVerifier = func(ctx context.Context, _ *http.Request, _ bootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); err != nil {
		t.Fatalf("restricted delegated route rejected: %v", err)
	}
	route.Policy.AuthorizationRoute = "POST /identity/protected/roles/{projectId}"
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{route}); err == nil {
		t.Fatal("restricted delegated route accepted an unrelated authorization policy")
	}
}

func TestValidateRoutesBindsDelegatedAliasToEquivalentCanonicalPolicy(t *testing.T) {
	canonical := validRoute(http.MethodPost, "/identity/protected/accounts/{projectId}")
	canonical.Service, canonical.Access = "identity", bootstrap.Protected
	canonical.RateLimit, canonical.RateLimitKey = 20, "identity.account.write"
	canonical.Policy = bootstrap.RoutePolicy{Capability: "identity.account.write", TargetScope: "PROJECT", RequireActor: true, RequireAuthorization: true, TargetProjectSource: "projectId"}
	alias := validRoute(http.MethodPost, "/identity/restricted/accounts/{projectId}")
	alias.Service, alias.Access, alias.Exposure = "identity", bootstrap.Restricted, bootstrap.Internal
	alias.RateLimit, alias.RateLimitKey = canonical.RateLimit, canonical.RateLimitKey
	alias.Policy = bootstrap.RoutePolicy{Capability: "identity.account.write", TargetScope: "PROJECT", RequireActor: true, RequireWorkload: true, TargetProjectSource: "projectId", AuthorizationRoute: "POST /identity/protected/accounts/{projectId}"}
	alias.WorkloadVerifier = func(ctx context.Context, _ *http.Request, _ bootstrap.RoutePolicy) (context.Context, error) {
		return ctx, nil
	}
	if err := bootstrap.ValidateRoutes(bootstrap.Routes{canonical, alias}); err != nil {
		t.Fatalf("equivalent delegated alias rejected: %v", err)
	}
	for name, mutate := range map[string]func(*bootstrap.Route){
		"wrong service":            func(route *bootstrap.Route) { route.Service = "audit" },
		"wrong method":             func(route *bootstrap.Route) { route.Method = http.MethodPut },
		"wrong capability":         func(route *bootstrap.Route) { route.Policy.Capability = "identity.account.read" },
		"wrong target":             func(route *bootstrap.Route) { route.Policy.TargetScope = "TENANT" },
		"wrong binding":            func(route *bootstrap.Route) { route.Policy.TargetProjectSource = "otherProject" },
		"different rate limit":     func(route *bootstrap.Route) { route.RateLimit++ },
		"different rate limit key": func(route *bootstrap.Route) { route.RateLimitKey = "identity.other.operation" },
	} {
		t.Run(name, func(t *testing.T) {
			changed := alias
			mutate(&changed)
			if err := bootstrap.ValidateRoutes(bootstrap.Routes{canonical, changed}); err == nil {
				t.Fatal("incompatible delegated alias was accepted")
			}
		})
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
