package impl_test

import (
	"context"
	"errors"
	coreannotation "grovehub/libs/core/annotation"
	domainconstants "grovehub/services/integration/internal/app/constants/domain"
	"reflect"
	"testing"

	"github.com/google/uuid"

	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection/impl"
	"grovehub/services/integration/internal/app/providers"
	"grovehub/services/integration/internal/app/providers/contracts"
	providerdto "grovehub/services/integration/internal/app/providers/dto"
	repository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/services/connection/operations/create/strategies/impl"
	validator "grovehub/services/integration/internal/app/validators/connection"
)

type fixture struct {
	calls   []string
	failure string
	err     error
	ctx     context.Context
	tenant  string
	input   dto.CreateConnection
	stored  entity.Connection
}

func (f *fixture) step(name string) error {
	f.calls = append(f.calls, name)
	if name == f.failure {
		return f.err
	}
	return nil
}

type validation struct {
	validator.ConnectionValidator
	f *fixture
}

func (v validation) CreateRules() coreannotation.ValidationRules[validator.CreateInput] {
	return coreannotation.ValidationRules[validator.CreateInput]{Validate: func(input validator.CreateInput) error {
		v.f.tenant, v.f.input = input.TenantID, input.Request
		return v.f.step("validate")
	}}
}

type provider struct{}

func (provider) Descriptor() providerdto.Descriptor {
	return providerdto.Descriptor{ID: "canonical-provider"}
}

type registry struct {
	contracts.Registry
	f *fixture
}

func (r registry) Find(id string) (providers.Provider, error) {
	if id != r.f.input.Provider {
		return nil, errors.New("wrong provider")
	}
	if err := r.f.step("provider"); err != nil {
		return nil, err
	}
	return provider{}, nil
}

type store struct {
	repository.ConnectionRepository
	f *fixture
}

func (s store) Create(ctx context.Context, value entity.Connection) error {
	s.f.ctx, s.f.stored = ctx, value
	return s.f.step("persist")
}

func TestConnectionCreationChain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	input := dto.CreateConnection{Provider: "requested-provider", OwnerGID: "owner"}
	for _, tc := range []struct {
		failure string
		calls   []string
	}{
		{"validate", []string{"validate"}},
		{"provider", []string{"validate", "provider"}},
		{"persist", []string{"validate", "provider", "persist"}},
		{"", []string{"validate", "provider", "persist"}},
	} {
		t.Run(tc.failure, func(t *testing.T) {
			f := &fixture{failure: tc.failure, err: errors.New("injected failure")}
			operation := impl.New(store{f: f}, registry{f: f}, validation{f: f}, mapper.NewConnectionMapper())
			out, err := operation.Execute(ctx, "tenant", input)
			if !reflect.DeepEqual(f.calls, tc.calls) || f.tenant != "tenant" || f.input != input {
				t.Fatalf("unexpected execution: %+v", f)
			}
			if tc.failure != "" {
				if !errors.Is(err, f.err) || out.ID != "" {
					t.Fatalf("unexpected failure: %+v %v", out, err)
				}
				return
			}
			id, parseErr := uuid.Parse(out.ID)
			if err != nil || parseErr != nil || id.Version() != 7 || f.ctx != ctx ||
				out.ID != f.stored.ID || out.TenantID != "tenant" || out.OwnerGID != "owner" ||
				out.Provider != "canonical-provider" || out.Status != domainconstants.PendingSetup ||
				out.CreatedAt.IsZero() || !out.CreatedAt.Equal(out.UpdatedAt) {
				t.Fatalf("unexpected connection: %+v %v", out, err)
			}
		})
	}
}
