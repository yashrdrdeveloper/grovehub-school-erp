package impl_test

import (
	"context"
	"errors"
	"testing"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/services/account/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	validatorimpl "grovehub/services/identity/internal/app/validators/account/impl"
)

type readOperations struct {
	calls int
}

func (r *readOperations) Get(context.Context, string) (dto.Account, error) {
	r.calls++
	return dto.Account{}, nil
}

func (r *readOperations) Search(context.Context, coresearch.Request) (coresearch.Result[dto.Account], error) {
	r.calls++
	return coresearch.Result[dto.Account]{}, nil
}

type readPolicy struct{}

func (readPolicy) Authorize(context.Context, string) error {
	return nil
}

func TestNormalizedAccountComposition(t *testing.T) {
	ctx := context.Background()
	reader := &readOperations{}
	service := impl.NewService(impl.Operations{Reader: reader, Policy: readPolicy{}, Validator: validatorimpl.New()})
	if _, err := service.Get(ctx, "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Search(ctx, coresearch.Request{}); err != nil {
		t.Fatal(err)
	}
	if reader.calls != 2 {
		t.Fatal("read operations not dispatched")
	}
	for _, action := range []string{"activate", "suspend", "deactivate", "unknown"} {
		if _, err := service.Transition(ctx, "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", action); !errors.Is(err, authorization.ErrForbidden) {
			t.Fatalf("direct lifecycle operation accepted: %s", action)
		}
	}
	missing := impl.NewService(impl.Operations{Policy: readPolicy{}})
	if _, err := missing.Get(ctx, "account"); !errors.Is(err, authorization.ErrUnavailable) {
		t.Fatal("missing reader accepted")
	}
	if _, err := missing.Search(ctx, coresearch.Request{}); !errors.Is(err, authorization.ErrUnavailable) {
		t.Fatal("missing search reader accepted")
	}
}
