package tenant_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/libs/platform/session"
)

func TestTenantStateLookup(t *testing.T) {
	ctx := context.Background()
	if session.WithTenantStateLookup(ctx, nil) != ctx ||
		session.WithTenantStateLookup(nil, nil) != nil {
		t.Fatal("missing dependency changed context")
	}
	for _, invalid := range []context.Context{nil, ctx} {
		if _, err := session.ResolveTenantState(invalid, "tenant"); !errors.Is(err, session.ErrTenantDenied) {
			t.Fatalf("missing lookup accepted: %v", err)
		}
	}
	if _, err := session.ResolveTenantState(ctx, ""); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("empty tenant accepted")
	}
	valid := session.TenantState{ProjectID: "project", Generation: 7, Active: true}
	bound := session.WithTenantStateLookup(ctx, func(_ context.Context, id string) (session.TenantState, error) {
		if id != "tenant" {
			return session.TenantState{}, errors.New("unknown tenant")
		}
		return valid, nil
	})
	got, err := session.ResolveTenantState(bound, "tenant")
	if err != nil || got != valid {
		t.Fatalf("wrong state: %+v, %v", got, err)
	}
	if generation, err := session.TenantGeneration(bound, "tenant"); err != nil || generation != 7 {
		t.Fatalf("generation not installed: %d, %v", generation, err)
	}
	if _, err := session.ResolveTenantState(bound, "foreign"); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("foreign tenant accepted")
	}
	for _, invalid := range []session.TenantState{
		{Generation: 7, Active: true},
		{ProjectID: "project", Active: true},
	} {
		unavailable := session.WithTenantStateLookup(ctx, func(context.Context, string) (session.TenantState, error) {
			return invalid, nil
		})
		if _, err := session.ResolveTenantState(unavailable, "tenant"); !errors.Is(err, session.ErrTenantDenied) {
			t.Fatal("invalid state accepted")
		}
	}
	cancelled, cancel := context.WithCancel(bound)
	cancel()
	if _, err := session.ResolveTenantState(cancelled, "tenant"); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("cancelled context accepted")
	}
	inflight, stop := context.WithCancel(ctx)
	inflight = session.WithTenantStateLookup(inflight, func(context.Context, string) (session.TenantState, error) {
		stop()
		return valid, nil
	})
	if _, err := session.ResolveTenantState(inflight, "tenant"); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("cancelled lookup accepted")
	}
}
