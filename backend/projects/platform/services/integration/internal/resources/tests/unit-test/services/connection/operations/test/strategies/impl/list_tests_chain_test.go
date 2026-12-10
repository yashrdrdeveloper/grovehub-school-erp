package impl_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	repository "grovehub/services/integration/internal/app/repository/connection"
	testrepo "grovehub/services/integration/internal/app/repository/connectiontest"
	"grovehub/services/integration/internal/app/services/connection/operations/test/strategies/impl"
	validatorimpl "grovehub/services/integration/internal/app/validators/connection/impl"
)

type listTestsFixture struct {
	calls   []string
	failure string
	err     error
	rows    []entity.ConnectionTest
}

type listTestsStore struct {
	repository.ConnectionRepository
	f *listTestsFixture
}

func (s listTestsStore) Get(_ context.Context, tenantID, id string) (entity.Connection, error) {
	s.f.calls = append(s.f.calls, "authorize:"+tenantID+":"+id)
	if s.f.failure == "authorize" {
		return entity.Connection{}, s.f.err
	}
	return entity.Connection{ID: id, TenantID: tenantID}, nil
}

func (s listTestsStore) ListTests(_ context.Context, id string) ([]entity.ConnectionTest, error) {
	s.f.calls = append(s.f.calls, "load:"+id)
	if s.f.failure == "load" {
		return nil, s.f.err
	}
	return s.f.rows, nil
}

type connectionTestsStore struct{ f *listTestsFixture }

var _ testrepo.Repository = connectionTestsStore{}

func (s connectionTestsStore) Create(context.Context, entity.ConnectionTest) error { return nil }
func (s connectionTestsStore) ListByConnection(_ context.Context, id string, _ int) ([]entity.ConnectionTest, error) {
	s.f.calls = append(s.f.calls, "load:"+id)
	if s.f.failure == "load" {
		return nil, s.f.err
	}
	return s.f.rows, nil
}

type listTestsMapper struct {
	mapper.ConnectionMapper
	f *listTestsFixture
}

func (m listTestsMapper) TestToResponse(value entity.ConnectionTest) dto.ConnectionTest {
	m.f.calls = append(m.f.calls, "map:"+value.ID)
	return dto.ConnectionTest{ID: value.ID, ConnectionID: value.ConnectionID}
}

func TestListTestsChain(t *testing.T) {
	for _, tc := range []struct {
		name    string
		failure string
		rows    []entity.ConnectionTest
		calls   []string
	}{
		{"tenant authorization failure", "authorize", nil, []string{"authorize:123e4567-e89b-42d3-a456-426614174000:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"}},
		{"repository failure", "load", nil, []string{"authorize:123e4567-e89b-42d3-a456-426614174000:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", "load:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"}},
		{"empty", "", nil, []string{"authorize:123e4567-e89b-42d3-a456-426614174000:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", "load:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"}},
		{"success", "", []entity.ConnectionTest{{ID: "first", ConnectionID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"}, {ID: "second", ConnectionID: "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"}}, []string{"authorize:123e4567-e89b-42d3-a456-426614174000:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", "load:0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa", "map:first", "map:second"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &listTestsFixture{failure: tc.failure, rows: tc.rows, err: errors.New("injected failure")}
			result, err := impl.New(nil, nil, listTestsStore{f: f}, connectionTestsStore{f}, nil, nil, listTestsMapper{f: f}, validatorimpl.NewConnectionValidator()).ListTests(context.Background(), "123e4567-e89b-42d3-a456-426614174000", "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa")
			if !reflect.DeepEqual(f.calls, tc.calls) {
				t.Fatalf("unexpected calls: %v", f.calls)
			}
			if tc.failure != "" {
				if !errors.Is(err, f.err) || result != nil {
					t.Fatalf("unexpected failure: %+v, %v", result, err)
				}
				return
			}
			if err != nil || result == nil || len(result) != len(tc.rows) {
				t.Fatalf("unexpected result: %+v, %v", result, err)
			}
			for i, row := range tc.rows {
				if result[i].ID != row.ID || result[i].ConnectionID != row.ConnectionID {
					t.Fatalf("unexpected mapped result: %+v", result[i])
				}
			}
		})
	}
}
