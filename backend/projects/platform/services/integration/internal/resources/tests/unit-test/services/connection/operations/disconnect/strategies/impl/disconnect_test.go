package impl_test

import (
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/database"
	coredatabase "grovehub/libs/core/database"
	"reflect"
	"testing"

	dto "grovehub/services/integration/internal/app/dto/connection"
	"grovehub/services/integration/internal/app/entity"
	mapper "grovehub/services/integration/internal/app/mappers/connection"
	repository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/services/connection/operations/disconnect/strategies/impl"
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

func (s store) Get(ctx context.Context, tenantID, resourceID string) (entity.Connection, error) {
	return entity.Connection{ID: resourceID, TenantID: tenantID}, nil
}

func (s store) Disconnect(ctx context.Context, tenantID, resourceID string) (entity.Connection, bool, error) {
	s.f.ctx = ctx
	s.f.calls = append(s.f.calls, "persist:"+tenantID+":"+resourceID)
	if s.f.failure == "persist" {
		return entity.Connection{}, false, s.f.err
	}
	return s.f.values[0], false, nil
}

type mapping struct {
	mapper.ConnectionMapper
	f *fixture
}

func (m mapping) ToResponse(value entity.Connection) dto.Connection {
	m.f.calls = append(m.f.calls, "map:"+value.ID)
	return dto.Connection{ID: value.ID, TenantID: value.TenantID}
}

func TestDisconnectConnectionChain(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, tc := range []struct {
		name    string
		failure string
		values  []entity.Connection
		calls   []string
	}{
		{"validation failure", "validate", nil, []string{"validate:tenant:resource"}},
		{"repository failure", "persist", nil, []string{"validate:tenant:resource", "persist:tenant:resource"}},
		{"success", "", []entity.Connection{{ID: "first", TenantID: "tenant"}}, []string{"validate:tenant:resource", "persist:tenant:resource", "map:first"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fixture{failure: tc.failure, err: errors.New("injected failure"), values: tc.values}
			var db *gorm.DB
			if tc.failure != "validate" {
				raw, mock, openErr := sqlmock.New()
				if openErr != nil {
					t.Fatal(openErr)
				}
				t.Cleanup(func() { raw.Close() })
				db, openErr = gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true, SkipDefaultTransaction: true})
				if openErr != nil {
					t.Fatal(openErr)
				}
				mock.ExpectBegin()
				if tc.failure == "persist" {
					mock.ExpectRollback()
				} else {
					mock.ExpectCommit()
				}
			}
			out, err := impl.New(coredatabase.NewUnitOfWork(db), nil, store{f: f}, nil, nil, validation{f: f}, mapping{f: f}).Execute(ctx, "tenant", "resource")
			if !reflect.DeepEqual(f.calls, tc.calls) {
				t.Fatalf("unexpected call order: %v", f.calls)
			}
			if tc.failure != "validate" && !database.TransactionActive(f.ctx) {
				t.Fatal("repository did not receive request context")
			}
			if tc.failure != "" {
				if !errors.Is(err, f.err) || out.ID != "" {
					t.Fatalf("unexpected failure: %+v, %v", out, err)
				}
				return
			}
			if err != nil || out.ID != "first" || out.TenantID != "tenant" {
				t.Fatalf("unexpected result: %+v, %v", out, err)
			}
		})
	}
}
