package bootstrap_test

import (
	"context"
	"net/http"
	"testing"

	"grovehub/libs/platform/bootstrap"
)

type routeRuntime struct{ routes bootstrap.Routes }

func (r routeRuntime) Routes() bootstrap.Routes { return r.routes }
func (routeRuntime) Start(context.Context) error { return nil }
func (routeRuntime) Ready(context.Context) error { return nil }
func (routeRuntime) Close(context.Context) error { return nil }

func TestValidateRoutesFailsClosedWithoutOwnerVerifier(t *testing.T) {
	route := bootstrap.Route{
		Service: "new-owner", Method: http.MethodPost, Pattern: "/new-owner/restricted/resource",
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		Access: bootstrap.Restricted, Exposure: bootstrap.Internal,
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
