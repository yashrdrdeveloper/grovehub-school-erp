package impl_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"grovehub/libs/platform/scope"
	statecontract "grovehub/services/integration/internal/app/repository/oauthstate"
	stateimpl "grovehub/services/integration/internal/app/repository/oauthstate/impl"
)

func TestOAuthStateConsumptionRequiresProjectMatch(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	raw, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{
		DisableAutomaticPing: true, SkipDefaultTransaction: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := scope.WithVerifiedExecution(context.Background(), scope.Execution{
		Target:     scope.Target{Level: scope.Project, ProjectID: project},
		Capability: "integration.oauth.callback", CallerProjectID: project,
		PrincipalType: scope.Workload, PrincipalID: "workload", WorkloadID: "workload",
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	projectID := project
	mock.ExpectQuery("DELETE FROM .*oauth_states.*WHERE .*hash.*expires_at.*project_id.*RETURNING").
		WithArgs("state-hash", now, project).
		WillReturnRows(sqlmock.NewRows([]string{"hash", "connection_id", "project_id"}))
	_, err = stateimpl.New(db).Consume(ctx, "state-hash", now, &projectID)
	if !errors.Is(err, statecontract.ErrNotFound) {
		t.Fatalf("foreign state accepted: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
