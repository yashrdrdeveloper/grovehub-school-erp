package impl_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"grovehub/services/identity/client/permissions"
	"grovehub/services/identity/internal/app/client/permissions/impl"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	identityauthorization "grovehub/services/identity/internal/app/services/authorization"
)

type authorizer struct {
	denied map[authconstants.PermissionCode]bool
	err    error
	calls  []authconstants.PermissionCode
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
	client := impl.New(a)
	request := permissions.CheckRequest{Permissions: []string{string(authconstants.AuditView), "UNKNOWN_CODE"}}
	response, err := client.Check(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	want := []permissions.Decision{{Code: string(authconstants.AuditView), Allowed: true}, {Code: "UNKNOWN_CODE", Allowed: false}}
	if !reflect.DeepEqual(response.Permissions, want) {
		t.Fatalf("decisions = %#v, want %#v", response.Permissions, want)
	}
	if !reflect.DeepEqual(a.calls, []authconstants.PermissionCode{authconstants.AuditView, "UNKNOWN_CODE"}) {
		t.Fatalf("authorizer calls = %#v", a.calls)
	}

	a.err = identityauthorization.ErrUnavailable
	if _, err := client.Check(ctx, permissions.CheckRequest{Permissions: []string{string(authconstants.AuditView)}}); !errors.Is(err, identityauthorization.ErrUnavailable) {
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
		{name: "nil client", client: impl.New(nil), ctx: context.Background(), input: permissions.CheckRequest{Permissions: []string{"X"}}},
		{name: "empty request", client: impl.New(&authorizer{}), ctx: context.Background()},
		{name: "nil context", client: impl.New(&authorizer{}), input: permissions.CheckRequest{Permissions: []string{"X"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.client.Check(tc.ctx, tc.input); err == nil {
				t.Fatal("invalid check accepted")
			}
		})
	}
}
