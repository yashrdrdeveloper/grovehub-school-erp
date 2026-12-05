package access_test

import (
	"context"
	"errors"
	"testing"

	"grovehub/launcher/internal/src/services/gateway/operations/tenant/access"
	platformauthorization "grovehub/libs/platform/authorization"
	"grovehub/libs/platform/session"
	"grovehub/services/registry/client/authorization"
)

type registryStateClient struct {
	projectID string
	tenantID  string
	state     authorization.TenantState
	err       error
	calls     int
}

func (c *registryStateClient) Verify(context.Context, platformauthorization.Request) (context.Context, error) {
	return nil, errors.New("unexpected credential verification")
}

func (c *registryStateClient) TenantState(_ context.Context, projectID, tenantID string) (authorization.TenantState, error) {
	c.projectID, c.tenantID = projectID, tenantID
	c.calls++
	return c.state, c.err
}

func TestRegistryTenantState(t *testing.T) {
	const projectID = "018e1234-1234-7123-8123-123456789abc"
	const tenantID = "018e1234-1234-7123-8123-123456789abd"
	client := &registryStateClient{state: authorization.TenantState{Active: true, SessionGeneration: 4}}
	lookup, err := access.NewRegistryTenantState(projectID, client)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	state, err := lookup(ctx, tenantID)
	if err != nil || state.ProjectID != projectID || state.Generation != 4 || !state.Active || client.projectID != projectID || client.tenantID != tenantID {
		t.Fatalf("unexpected lookup state %+v, %v", state, err)
	}
	check := session.ActiveTenantCheck(lookup)
	if generation, err := check(ctx, tenantID); err != nil || generation != 4 {
		t.Fatalf("unexpected generation %d, %v", generation, err)
	}
	client.state.Active = false
	if _, err := check(ctx, tenantID); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("disabled tenant accepted")
	}
	client.state.Active = true
	client.state.SessionGeneration = 5
	if err := session.CheckTenantSession(session.WithTenantCheck(ctx, check), tenantID, 4); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("stale credential accepted after reactivation")
	}
	client.err = errors.New("registry unavailable")
	if _, err := lookup(ctx, tenantID); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("registry failure did not deny access")
	}
	calls := client.calls
	if _, err := lookup(ctx, "invalid"); !errors.Is(err, session.ErrTenantDenied) || client.calls != calls {
		t.Fatal("invalid tenant reached registry")
	}
	if _, err := access.NewRegistryTenantState("invalid", client); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("invalid project accepted")
	}
	if _, err := access.NewRegistryTenantState(projectID, nil); !errors.Is(err, session.ErrTenantDenied) {
		t.Fatal("missing registry accepted")
	}
}
