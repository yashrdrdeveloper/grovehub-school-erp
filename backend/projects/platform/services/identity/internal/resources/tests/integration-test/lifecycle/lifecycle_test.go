package lifecycle_test

import (
	"context"
	"net/http"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type unknownOwnerRuntime struct{}

func (unknownOwnerRuntime) Routes() platformbootstrap.Routes {
	return platformbootstrap.Routes{{
		Service: "future-service", Method: http.MethodGet, Pattern: "/future/items",
		Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
		Access:  platformbootstrap.Protected, Exposure: platformbootstrap.Internal,
		Policy: platformbootstrap.RoutePolicy{
			Capability: "future.items.read", TargetScope: "PLATFORM", RequireWorkload: true,
		},
		WorkloadVerifier: func(ctx context.Context, _ *http.Request, _ platformbootstrap.RoutePolicy) (context.Context, error) {
			return ctx, nil
		},
	}}
}
func (unknownOwnerRuntime) Start(context.Context) error { return nil }
func (unknownOwnerRuntime) Ready(context.Context) error { return nil }
func (unknownOwnerRuntime) Close(context.Context) error { return nil }

func TestUnknownServiceRouteUsesGenericComposition(t *testing.T) {
	ctx := context.Background()
	runtimes, err := platformbootstrap.BuildAll(ctx, []platformbootstrap.Entry{{
		Name: "future-service",
		Build: func(context.Context) (platformbootstrap.Runtime, error) {
			return unknownOwnerRuntime{}, nil
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	routes, err := platformbootstrap.CollectRoutes(runtimes)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 || routes[0].Service != "future-service" || routes[0].Policy.Capability != "future.items.read" {
		t.Fatalf("unexpected collected route: %#v", routes)
	}
	if err := platformbootstrap.CloseAll(ctx, runtimes); err != nil {
		t.Fatal(err)
	}
}
