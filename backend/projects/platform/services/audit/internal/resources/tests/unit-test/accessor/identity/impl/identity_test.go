package impl_test

import (
	"context"
	"errors"
	"testing"

	identityaccessor "grovehub/services/audit/internal/app/accessor/identity"
	identityaccessorimpl "grovehub/services/audit/internal/app/accessor/identity/impl"
	permissions "grovehub/services/identity/client/permissions"
)

type permissionClient struct {
	permissions.Client
	ctx     context.Context
	request permissions.CheckRequest
	err     error
}

func (client *permissionClient) Check(ctx context.Context, request permissions.CheckRequest) (permissions.CheckResponse, error) {
	client.ctx = ctx
	client.request = request
	return permissions.CheckResponse{Permissions: []permissions.Decision{{Code: "activity.view", Allowed: true}}}, client.err
}

type registrar struct{ permissions.Registrar }

func (registrar) Register(context.Context, permissions.Registration) (permissions.RegistrationResult, error) {
	return permissions.RegistrationResult{}, nil
}

func TestIdentityAccessorForwardsPermissionCheck(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller-context")
	failure := errors.New("identity unavailable")
	client := &permissionClient{err: failure}
	boundary := identityaccessorimpl.New(client, registrar{}, nil)
	request := identityaccessor.CheckRequest{Permissions: []string{"activity.view"}}
	response, err := boundary.Check(ctx, request)
	if err != failure || len(response.Permissions) != 1 || !response.Permissions[0].Allowed {
		t.Fatalf("Check() = (%+v, %v), want provider response and original error", response, err)
	}
	if client.ctx != ctx || len(client.request.Permissions) != 1 || client.request.Permissions[0] != request.Permissions[0] {
		t.Fatalf("provider call = (ctx=%v, request=%+v), caller values were not forwarded", client.ctx, client.request)
	}
}
