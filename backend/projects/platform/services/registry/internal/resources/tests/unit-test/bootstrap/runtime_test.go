package bootstrap_test

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"grovehub/services/registry"
)

func TestRegistryRuntimeRejectsInvalidDependencies(t *testing.T) {
	for _, input := range []registry.Dependencies{
		{},
		{DB: &gorm.DB{}},
		{DB: &gorm.DB{}, Audience: " deployment "},
		{Audience: "deployment"},
	} {
		if runtime, err := registry.Bootstrap().Build(context.Background(), input); err == nil || runtime != nil {
			t.Fatal("invalid dependencies accepted")
		}
	}
}

func TestRegistryRoutesRemainRestrictedAndInternal(t *testing.T) {
	// A zero-value DB ensures runtime construction does not perform I/O.
	runtime, err := registry.Bootstrap().Build(context.Background(), registry.Dependencies{
		DB: &gorm.DB{}, Audience: "test-deployment",
	})
	if err != nil {
		t.Fatal(err)
	}
	if runtime.Authorization() == nil {
		t.Fatal("missing authorization client")
	}
	routes := runtime.Routes()
	if len(routes) == 0 {
		t.Fatal("Registry returned no routes")
	}
	for _, route := range routes {
		if route.Access != "RESTRICTED" || route.Exposure != "INTERNAL" || route.Handler == nil {
			t.Fatalf("Registry route is not restricted/internal: %+v", route)
		}
	}
}
