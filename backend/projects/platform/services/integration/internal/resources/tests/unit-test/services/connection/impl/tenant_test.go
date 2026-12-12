package impl_test

import (
	"context"
	"encoding/json"
	"errors"
	"grovehub/services/integration/internal/app/services/connection/impl"
	"testing"

	"grovehub/libs/platform/scope"
	schoolgateway "grovehub/libs/platform/session"
	"grovehub/services/integration/internal/app/constants/authorization"
	dto "grovehub/services/integration/internal/app/dto/connection"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	service "grovehub/services/integration/internal/app/services/connection"
	helpers "grovehub/services/integration/internal/app/services/connection/helpers"
)

type boundaryFake struct {
	service.ConnectionService
	calls int
}

func (f *boundaryFake) ExecuteSystemMail(ctx context.Context, tenant string, _ json.RawMessage) (any, error) {
	f.calls++
	if _, err := helpers.RequireTenantGeneration(ctx, tenant); err != nil {
		return nil, err
	}
	return "sent", nil
}
func (f *boundaryFake) Get(context.Context, string, string) (dto.Connection, error) {
	f.calls++
	return dto.Connection{}, nil
}
func (f *boundaryFake) ExecuteAction(context.Context, string, string, providerdto.Action, json.RawMessage) (any, error) {
	f.calls++
	return nil, nil
}

func TestDirectIntegrationBoundary(t *testing.T) {
	base := &boundaryFake{}
	active, available := false, true
	guarded := impl.WithTenantState(base, func(_ context.Context, tenant string) (schoolgateway.TenantState, error) {
		if !available {
			return schoolgateway.TenantState{}, errors.New("registry unavailable")
		}
		return schoolgateway.TenantState{ProjectID: "project", Generation: 2, Active: active}, nil
	})
	ctx := context.Background()
	if _, err := guarded.ExecuteSystemMail(ctx, "school", nil); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("disabled school accepted", err)
	}
	if _, err := guarded.Get(ctx, "school", "connection"); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("disabled read accepted", err)
	}
	active = true
	available = false
	if _, err := guarded.ExecuteSystemMail(ctx, "school", nil); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("unavailable registry accepted", err)
	}
	available = true
	stale := schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{AccountID: "account", SessionID: "session", TenantID: "school", SessionGeneration: 1})
	if _, err := guarded.ExecuteSystemMail(stale, "school", nil); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("stale actor accepted", err)
	}
	if base.calls != 0 {
		t.Fatal("denied calls reached service")
	}
	if _, err := guarded.ExecuteSystemMail(ctx, "school", nil); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("unverified service call accepted", err)
	}
	scoped, err := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target:     scope.Target{Level: scope.Tenant, ProjectID: "project", TenantID: "school"},
		Capability: authorization.SystemMailCapability, PrincipalType: scope.Workload,
		PrincipalID: "mail-worker", WorkloadID: "mail-worker",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := guarded.ExecuteSystemMail(scoped, "school", nil); err != nil {
		t.Fatal("verified system mail call denied", err)
	}
	if _, err := guarded.ExecuteAction(scoped, "school", "connection", providerdto.Action("account.delete"), nil); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("mail workload executed an unrelated provider action", err)
	}
	if _, err := guarded.ExecuteAction(scoped, "school", "connection", providerdto.Action("mail.send"), nil); err != nil {
		t.Fatal("verified mail action denied", err)
	}
	if base.calls != 2 {
		t.Fatal("active direct call not forwarded")
	}
}

func TestDirectIntegrationScopeIsolation(t *testing.T) {
	base := &boundaryFake{}
	guarded := impl.WithTenantState(base, func(_ context.Context, tenant string) (schoolgateway.TenantState, error) {
		return schoolgateway.TenantState{ProjectID: "project", Generation: 2, Active: true}, nil
	})
	ctx := context.Background()
	for _, target := range []scope.Target{
		{Level: scope.Platform},
		{Level: scope.Project, ProjectID: "project"},
		{Level: scope.Tenant, ProjectID: "other", TenantID: "school"},
		{Level: scope.Tenant, ProjectID: "project", TenantID: "other"},
	} {
		scoped, err := scope.WithVerifiedExecution(ctx, scope.Execution{Target: target, Capability: "integration.mail.send", PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = guarded.ExecuteSystemMail(scoped, "school", nil); !errors.Is(err, helpers.ErrConnectionInactive) {
			t.Fatal("incorrect target accepted", target, err)
		}
	}
	actor := schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{ProjectID: "other", TenantID: "school", AccountID: "account", SessionID: "session", SessionGeneration: 2})
	if _, err := guarded.Get(actor, "school", "connection"); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("incorrect actor project accepted", err)
	}
	crossTenantActor := schoolgateway.WithPrincipal(ctx, schoolgateway.Principal{ProjectID: "project", TenantID: "other", AccountID: "account", SessionID: "session", SessionGeneration: 2})
	if _, err := guarded.Get(crossTenantActor, "school", "connection"); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("cross-tenant actor accepted", err)
	}
	if _, err := guarded.Get(ctx, "school", "connection"); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("unscoped workload access accepted for an actor-only operation", err)
	}
	if base.calls != 0 {
		t.Fatal("denied requests reached service", base.calls)
	}
	scoped, err := scope.WithVerifiedExecution(ctx, scope.Execution{Target: scope.Target{Level: scope.Tenant, ProjectID: "project", TenantID: "school"}, Capability: authorization.SystemMailCapability, PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = guarded.ExecuteSystemMail(scoped, "school", nil); err != nil {
		t.Fatal("correct scope denied", err)
	}
	if base.calls != 1 {
		t.Fatal("valid request not forwarded")
	}
}

func TestMissingTenantStateLookupFailsClosed(t *testing.T) {
	base := &boundaryFake{}
	guarded := impl.WithTenantState(base, nil)
	if _, err := guarded.Get(context.Background(), "school", "connection"); !errors.Is(err, helpers.ErrConnectionInactive) {
		t.Fatal("missing tenant-state lookup allowed actor-facing service access", err)
	}
	if base.calls != 0 {
		t.Fatal("missing tenant-state lookup reached the underlying service")
	}
}
