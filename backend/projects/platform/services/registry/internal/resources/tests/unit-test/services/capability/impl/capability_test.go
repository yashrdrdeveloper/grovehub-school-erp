package impl_test

import (
	"context"
	"errors"
	"testing"

	platformbootstrap "grovehub/libs/platform/bootstrap"
	"grovehub/libs/platform/scope"
	registrycapability "grovehub/services/registry/internal/app/constants/authorization"
	dto "grovehub/services/registry/internal/app/dto/capability"
	repo "grovehub/services/registry/internal/app/repository/capability"
	capabilityservice "grovehub/services/registry/internal/app/services/capability"
	serviceimpl "grovehub/services/registry/internal/app/services/capability/impl"
)

type repository struct {
	values          []repo.Registration
	bootstrapValues []repo.Registration
	err             error
}

var _ repo.Repository = (*repository)(nil)

func (r *repository) Register(_ context.Context, values []repo.Registration) (int, error) {
	r.values = values
	return len(values), r.err
}

func (r *repository) RegisterBootstrap(_ context.Context, values []repo.Registration) (int, error) {
	r.bootstrapValues = values
	return len(values), r.err
}

func authorizedContext(principal scope.PrincipalType, grant bool) context.Context {
	ctx := context.Background()
	workloadID := "11111111-1111-4111-8111-111111111111"
	capability := "unrelated.capability"
	if grant {
		capability = registrycapability.CapabilityRegister
	}
	execution := scope.Execution{
		Target: scope.Target{Level: scope.Platform}, Capability: capability,
		PrincipalType: principal, PrincipalID: workloadID, WorkloadID: workloadID,
	}
	if principal == scope.User {
		execution.PrincipalID = "user"
		execution.CallerProjectID = "caller-project"
		execution.SessionID = "session"
	}
	verified, _ := scope.WithVerifiedExecution(ctx, scope.Execution{
		Target: execution.Target, Capability: execution.Capability,
		PrincipalType: execution.PrincipalType, PrincipalID: execution.PrincipalID,
		WorkloadID: execution.WorkloadID, CallerProjectID: execution.CallerProjectID,
		SessionID: execution.SessionID,
	})
	return verified
}

func TestRegisterBindsDefinitionsToVerifiedWorkloadWithoutGranting(t *testing.T) {
	owner := "11111111-1111-4111-8111-111111111111"
	store := &repository{}
	result, err := serviceimpl.New(store).Register(authorizedContext(scope.Workload, true), dto.RegisterInput{
		Capabilities: []dto.Definition{{Code: "foundation.persons.resolve", Scope: scope.Platform}},
	})
	if err != nil || result != 1 || len(store.values) != 1 || store.values[0].RegisteredByWorkload != owner {
		t.Fatalf("unexpected provider registration: count=%d values=%+v err=%v", result, store.values, err)
	}
}

func TestRegisterFailsClosedAndRejectsInvalidOrDuplicateDefinitions(t *testing.T) {
	for _, ctx := range []context.Context{
		authorizedContext(scope.Workload, false),
		authorizedContext(scope.User, true),
	} {
		store := &repository{}
		if _, err := serviceimpl.New(store).Register(ctx, dto.RegisterInput{Capabilities: []dto.Definition{{Code: "service.read", Scope: scope.Project}}}); !errors.Is(err, capabilityservice.ErrRegistrationDenied) {
			t.Fatalf("unauthorized registration accepted: %v", err)
		}
		if len(store.values) != 0 {
			t.Fatal("unauthorized request reached repository")
		}
	}
	for _, input := range []dto.RegisterInput{
		{},
		{Capabilities: []dto.Definition{{Code: "registry.workload.create", Scope: scope.Platform}}},
		{Capabilities: []dto.Definition{{Code: "bad", Scope: scope.Platform}}},
		{Capabilities: []dto.Definition{{Code: "service.read", Scope: scope.Project}, {Code: "service.read", Scope: scope.Project}}},
	} {
		if _, err := serviceimpl.New(&repository{}).Register(authorizedContext(scope.Workload, true), input); !errors.Is(err, capabilityservice.ErrInvalidRegistration) {
			t.Fatalf("invalid registration accepted: %v", err)
		}
	}
}

func TestRegistrationRejectsNilWorkloadIdentity(t *testing.T) {
	// A malformed workload execution cannot be marked verified; the service
	// must deny an absent/unverified identity before reaching persistence.
	ctx := context.Background()
	if _, err := serviceimpl.New(&repository{}).Register(ctx, dto.RegisterInput{Capabilities: []dto.Definition{{Code: "service.read", Scope: scope.Project}}}); !errors.Is(err, capabilityservice.ErrRegistrationDenied) {
		t.Fatalf("missing workload identity accepted: %v", err)
	}
}

func TestBootstrapProvisioningUsesOwnerDefinitionsWithoutGranting(t *testing.T) {
	store := &repository{}
	err := serviceimpl.New(store).ProvisionBootstrap(context.Background(), []platformbootstrap.CapabilityDefinition{
		{Code: "foundation.persons.resolve", Scope: "PLATFORM"},
		{Code: "registry.capability.register", Scope: "PLATFORM"},
	})
	if err != nil || len(store.bootstrapValues) != 1 || store.bootstrapValues[0].RegisteredByWorkload != "" || len(store.values) != 0 {
		t.Fatalf("unexpected trusted catalog provisioning: bootstrap=%+v workload=%+v err=%v", store.bootstrapValues, store.values, err)
	}
}
