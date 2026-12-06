package impl_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"grovehub/services/identity/client/permissions"
	"grovehub/services/identity/internal/app/client/permissions/impl"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	registryrepo "grovehub/services/identity/internal/app/repository/registry"
	identityauthorization "grovehub/services/identity/internal/app/services/authorization"
	registryservice "grovehub/services/identity/internal/app/services/registry"
)

type authorizer struct {
	denied map[authconstants.PermissionCode]bool
	err    error
	calls  []authconstants.PermissionCode
}

type registryClient struct {
	request registryservice.Request
}

func (r *registryClient) Register(_ context.Context, request registryservice.Request) (registryrepo.Result, error) {
	r.request = request
	return registryrepo.Result{FeaturesCreated: 1, PermissionsCreated: 1}, nil
}

func (a *authorizer) Require(_ context.Context, code authconstants.PermissionCode) error {
	a.calls = append(a.calls, code)
	if a.err != nil {
		return a.err
	}
	if a.denied[code] {
		return identityauthorization.ErrForbidden
	}
	return nil
}

func (*authorizer) Effective(context.Context) ([]authconstants.PermissionCode, error) {
	return nil, nil
}

func TestCheckUsesVerifiedAuthorizerAndFailsClosed(t *testing.T) {
	ctx := context.Background()
	a := &authorizer{denied: map[authconstants.PermissionCode]bool{"UNKNOWN_CODE": true}}
	client := impl.New(a, nil)
	const auditOwnedCode = "AUDIT_ACTIVITY_VIEW"
	request := permissions.CheckRequest{Permissions: []string{auditOwnedCode, "UNKNOWN_CODE"}}
	response, err := client.Check(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	want := []permissions.Decision{{Code: auditOwnedCode, Allowed: true}, {Code: "UNKNOWN_CODE", Allowed: false}}
	if !reflect.DeepEqual(response.Permissions, want) {
		t.Fatalf("decisions = %#v, want %#v", response.Permissions, want)
	}
	if !reflect.DeepEqual(a.calls, []authconstants.PermissionCode{auditOwnedCode, "UNKNOWN_CODE"}) {
		t.Fatalf("authorizer calls = %#v", a.calls)
	}

	a.err = identityauthorization.ErrUnavailable
	if _, err := client.Check(ctx, permissions.CheckRequest{Permissions: []string{auditOwnedCode}}); !errors.Is(err, identityauthorization.ErrUnavailable) {
		t.Fatalf("unavailable authorization returned %v", err)
	}
}

func TestCheckRejectsIncompleteRequests(t *testing.T) {
	for _, tc := range []struct {
		name   string
		client permissions.Client
		ctx    context.Context
		input  permissions.CheckRequest
	}{
		{name: "nil client", client: impl.New(nil, nil), ctx: context.Background(), input: permissions.CheckRequest{Permissions: []string{"X"}}},
		{name: "empty request", client: impl.New(&authorizer{}, nil), ctx: context.Background()},
		{name: "nil context", client: impl.New(&authorizer{}, nil), input: permissions.CheckRequest{Permissions: []string{"X"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.client.Check(tc.ctx, tc.input); err == nil {
				t.Fatal("invalid check accepted")
			}
		})
	}
}

func TestRegisterForwardsDefinitionsWithoutGranting(t *testing.T) {
	registry := &registryClient{}
	client := impl.New(nil, registry)
	request := permissions.Registration{
		Module:   "AUDIT",
		Features: []permissions.FeatureDefinition{{Code: "AUDIT_ACTIVITY_MANAGEMENT", Name: "Audit activity"}},
		Permissions: []permissions.PermissionDefinition{{Code: "AUDIT_ACTIVITY_VIEW", Name: "View tenant audit activity",
			Feature: "AUDIT_ACTIVITY_MANAGEMENT", Delegation: "TENANT_DELEGABLE"}},
	}
	result, err := client.Register(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if result != (permissions.RegistrationResult{FeaturesCreated: 1, PermissionsCreated: 1}) {
		t.Fatalf("registration result = %#v", result)
	}
	if registry.request.Module != "AUDIT" || len(registry.request.FeatureDefinitions) != 1 || len(registry.request.PermissionDefinitions) != 1 {
		t.Fatalf("Identity did not receive the owned definition batch: %#v", registry.request)
	}
	if len(registry.request.Features) != 0 || len(registry.request.Permissions) != 0 {
		t.Fatal("registration included activation or grant instructions")
	}
}
