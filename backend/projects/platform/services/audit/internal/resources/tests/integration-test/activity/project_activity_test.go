package activity_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"grovehub/libs/platform/scope"
	auditbootstrap "grovehub/services/audit/bootstrap"
	capability "grovehub/services/audit/internal/app/constants/authorization"
	dto "grovehub/services/audit/internal/app/dto/projectactivity"
	activitymapper "grovehub/services/audit/internal/app/mappers/projectactivity/impl"
	repository "grovehub/services/audit/internal/app/repository/projectactivity"
	repoimpl "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	"grovehub/services/audit/internal/app/services/projectactivity/impl"
	activityvalidator "grovehub/services/audit/internal/app/validators/projectactivity/impl"
)

func TestProjectActivityImmutableDelivery(t *testing.T) {
	dsn := os.Getenv("AUDIT_TEST_DSN")
	if dsn == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var name string
	if err = db.Raw("SELECT current_database()").Scan(&name).Error; err != nil || name != "groovehub_rbac_test" {
		t.Fatal("disposable database required")
	}
	if err = auditbootstrap.Operator().Migration().Run(ctx, db); err != nil {
		t.Fatal(err)
	}
	project, other, workload := uuid.NewString(), uuid.NewString(), uuid.NewString()
	auth := func(project, workload, permission string) context.Context {
		value, err := scope.WithVerifiedExecution(ctx, scope.Execution{Target: scope.Target{Level: scope.Project, ProjectID: project}, Capability: permission, PrincipalType: scope.Workload, PrincipalID: workload, WorkloadID: workload})
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	svc := impl.New(repoimpl.New(db), activityvalidator.New(), activitymapper.NewProjectActivityMapper())
	input := dto.Input{EventID: uuid.NewString(), ActorID: uuid.NewString(), ResourceID: uuid.NewString(), Operation: "REQUEST_APPROVED", OccurredAt: time.Now().UTC()}
	write := auth(project, workload, capability.ProjectActivityWrite)
	if err = svc.Write(write, project, input); err != nil {
		t.Fatal(err)
	}
	if err = svc.Write(write, project, input); err != nil {
		t.Fatal("identical retry", err)
	}
	changed := input
	changed.Operation = "REQUEST_REJECTED"
	if err = svc.Write(write, project, changed); !errors.Is(err, repository.ErrConflict) {
		t.Fatal("conflict accepted", err)
	}
	if err = svc.Write(auth(project, uuid.NewString(), capability.ProjectActivityWrite), project, input); !errors.Is(err, repository.ErrConflict) {
		t.Fatal("different workload retry accepted", err)
	}
	if err = svc.Write(auth(other, workload, capability.ProjectActivityWrite), other, changed); err != nil {
		t.Fatal("project-local ID not isolated", err)
	}
	raceProject := uuid.NewString()
	raceInput := input
	raceInput.EventID = uuid.NewString()
	raceWrite := auth(raceProject, workload, capability.ProjectActivityWrite)
	var writes sync.WaitGroup
	writeErrors := make(chan error, 8)
	for range 8 {
		writes.Add(1)
		go func() {
			defer writes.Done()
			writeErrors <- svc.Write(raceWrite, raceProject, raceInput)
		}()
	}
	writes.Wait()
	close(writeErrors)
	for err := range writeErrors {
		if err != nil {
			t.Fatal("concurrent identical retry failed", err)
		}
	}
	racePage, err := svc.Search(auth(raceProject, workload, capability.ProjectActivityRead), raceProject, dto.SearchInput{PageNumber: 1, RowSize: 25})
	if err != nil || len(racePage.Records) != 1 {
		t.Fatal("concurrent immutable delivery was not stored exactly once", racePage, err)
	}
	for _, id := range []string{project, other} {
		page, err := svc.Search(auth(id, workload, capability.ProjectActivityRead), id, dto.SearchInput{PageNumber: 1, RowSize: 25})
		if err != nil || len(page.Records) != 1 || page.Records[0].ProjectID != id || page.Records[0].EventID != input.EventID {
			t.Fatal(page, err)
		}
	}
	if err = db.Exec("DELETE FROM audit.project_activities WHERE project_id=? AND event_id=?", project, input.EventID).Error; err == nil {
		t.Fatal("deletion accepted")
	}
}
