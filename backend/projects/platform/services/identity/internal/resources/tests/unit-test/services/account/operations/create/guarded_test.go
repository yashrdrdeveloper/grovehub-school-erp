package create_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account/operations/create/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/security/operations/routepolicy"
)

type policyFunc func(context.Context, string) error

func (f policyFunc) Authorize(ctx context.Context, pattern string) error { return f(ctx, pattern) }

type gateFunc func(context.Context) error

func (f gateFunc) Require(ctx context.Context) error { return f(ctx) }

type registerFunc func(context.Context, dto.Create, string) (dto.CreateResult, error)

func (f registerFunc) Execute(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	return f(ctx, request, key)
}

var _ routepolicy.Authorizer = policyFunc(nil)
var _ routepolicy.ExecutionGate = gateFunc(nil)
var _ register.Operation = registerFunc(nil)

func TestCreatePreservesAuthorizationPrecedence(t *testing.T) {
	denied := authorization.ErrForbidden
	var calls []string
	operation := impl.New(
		policyFunc(func(context.Context, string) error {
			calls = append(calls, "authorize")
			return denied
		}),
		gateFunc(func(context.Context) error {
			calls = append(calls, "gate")
			return nil
		}),
		registerFunc(func(context.Context, dto.Create, string) (dto.CreateResult, error) {
			calls = append(calls, "register")
			return dto.CreateResult{}, nil
		}),
	)

	if _, err := operation.Create(context.Background(), dto.Create{}, ""); !errors.Is(err, denied) {
		t.Fatalf("expected authorization error, got %v", err)
	}
	if !reflect.DeepEqual(calls, []string{"authorize"}) {
		t.Fatalf("authorization failure reached later stages: %v", calls)
	}
}
