package impl_test

import (
	"context"
	"errors"
	coreannotation "grovehub/libs/core/annotation"
	"reflect"
	"testing"

	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	repository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/services/connection/operations/list/strategies/impl"
	validator "grovehub/services/integration/internal/app/validators/connection"
)

type fixture struct {
	calls   []string
	failure string
	err     error
	ctx     context.Context
	values  []entity.Connection
}

type validation struct {
	validator.ConnectionValidator
	f *fixture
}

func (v validation) PairRules() coreannotation.ValidationRules[validator.PairInput] {
	return coreannotation.ValidationRules[validator.PairInput]{Validate: func(input validator.PairInput) error {
		v.f.calls = append(v.f.calls, "validate:"+input.TenantID+":"+input.ResourceID)
		if v.f.failure == "validate" {
			return v.f.err
		}
		return nil
	}}
}

type store struct {
	repository.ConnectionRepository
	f *fixture
}

func (s store) List(ctx context.Context, tenantID, resourceID string) ([]entity.Connection, error) {
	s.f.ctx = ctx
	s.f.calls = append(s.f.calls, "load:"+tenantID+":"+resourceID)
	if s.f.failure == "load" {
		return nil, s.f.err
	}
	return s.f.values, nil
}

type mapping struct {
	mapper.ConnectionMapper
	f *fixture
}

func (m mapping) ToResponse(value entity.Connection) dto.Connection {
	m.f.calls = append(m.f.calls, "map:"+value.ID)
	return dto.Connection{ID: value.ID, TenantID: value.TenantID}
}

func TestListConnectionChain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, tc := range []struct {
		name    string
		failure string
		values  []entity.Connection
		calls   []string
	}{
		{"validation failure", "validate", nil, []string{"validate:tenant:resource"}},
		{"repository failure", "load", nil, []string{"validate:tenant:resource", "load:tenant:resource"}},
		{"success", "", []entity.Connection{{ID: "first", TenantID: "tenant"}, {ID: "second", TenantID: "tenant"}}, []string{"validate:tenant:resource", "load:tenant:resource", "map:first", "map:second"}},
		{"empty", "", nil, []string{"validate:tenant:resource", "load:tenant:resource"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fixture{failure: tc.failure, err: errors.New("injected failure"), values: tc.values}
			out, err := impl.New(store{f: f}, validation{f: f}, mapping{f: f}).Execute(ctx, "tenant", "resource")
			if !reflect.DeepEqual(f.calls, tc.calls) {
				t.Fatalf("unexpected call order: %v", f.calls)
			}
			if tc.failure != "validate" && f.ctx != ctx {
				t.Fatal("repository did not receive request context")
			}
			if tc.failure != "" {
				if !errors.Is(err, f.err) || out != nil {
					t.Fatalf("unexpected failure: %+v, %v", out, err)
				}
				return
			}
			if err != nil || out == nil || len(out) != len(tc.values) {
				t.Fatalf("unexpected result: %+v, %v", out, err)
			}
			for i, value := range tc.values {
				if out[i].ID != value.ID || out[i].TenantID != value.TenantID {
					t.Fatalf("unexpected mapping at index %d: %+v", i, out[i])
				}
			}
		})
	}
}
