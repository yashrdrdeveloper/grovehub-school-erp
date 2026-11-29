package provisioning_test

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/provisioning"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/resources/migrations"
	coredatabase "grovehub/libs/core/database"
)

type activationRegistry struct {
	mu             sync.Mutex
	tenant         platformregistry.Tenant
	reads, changes int
	loseResponse   bool
	arrivals       chan struct{}
	release        chan struct{}
}

func (r *activationRegistry) Get(ctx context.Context, _ string) (platformregistry.Tenant, error) {
	r.mu.Lock()
	r.reads++
	tenant := r.tenant
	arrivals, release := r.arrivals, r.release
	r.mu.Unlock()
	if arrivals != nil {
		select {
		case arrivals <- struct{}{}:
		case <-ctx.Done():
			return platformregistry.Tenant{}, ctx.Err()
		}
		select {
		case <-release:
		case <-ctx.Done():
			return platformregistry.Tenant{}, ctx.Err()
		}
	}
	return tenant, nil
}

func (r *activationRegistry) ChangeStatus(_ context.Context, _ string, _ int64, _ string) (platformregistry.Tenant, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.changes++
	r.tenant.Status = "ACTIVE"
	r.tenant.Version = 2
	if r.loseResponse {
		return platformregistry.Tenant{}, errors.New("lost acknowledgement")
	}
	return r.tenant, nil
}

func TestActivationApprovalAndRecovery(t *testing.T) {
	dsn := os.Getenv("INTERNAL_TOOL_AUTH_TEST_DSN")
	if dsn == "" {
		t.Skip("disposable database required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := coredatabase.OpenProjectPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRowContext(ctx, "SELECT current_database()").Scan(&name); err != nil || name != "internal_test" {
		t.Fatal("disposable database required")
	}
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	project, tenant := uuid.NewString(), uuid.NewString()
	requester, reviewer := uuid.NewString(), uuid.NewString()
	template, environment := uuid.NewString(), uuid.NewString()
	ref, envCode := "school-"+tenant, "env-"+environment
	for _, op := range []struct{ id, persona string }{{requester, "L1"}, {reviewer, "L2"}} {
		exec(`INSERT INTO internal_tool.operators(id,email,password_salt,password_hash,persona)
VALUES($1,$2,$3,$4,$5)`, op.id, op.id+"@example.test", make([]byte, 16), make([]byte, 32), op.persona)
	}
	exec(`INSERT INTO internal_tool.environments(id,code,name,created_by) VALUES($1,$2,'Test',$3)`, environment, envCode, requester)
	exec(`INSERT INTO internal_tool.api_templates(id,code,version,module,method,endpoint,scope,headers,body_schema,created_by)
VALUES($1,$2,1,'registry','PATCH',$3,'SCHOOL','{}','{}',$4)`, template, "activate-"+template,
		"/registry/restricted/projects/"+project+"/tenants/${schoolId}/status", requester)
	exec(`INSERT INTO internal_tool.tenant_provisioning(project_id,external_reference,name,tenant_id,stage)
VALUES($1,$2,'School',$3,'METADATA_VERIFIED')`, project, ref, tenant)

	approval := func(school string, version int) provisioning.ActivationApproval {
		t.Helper()
		a := provisioning.ActivationApproval{
			ExecutionID: uuid.NewString(), RequestID: uuid.NewString(), TemplateID: template,
			EnvironmentCode: envCode, OperatorIDs: requester+","+reviewer,
		}
		exec(`INSERT INTO internal_tool.approval_requests(id,template_id,environment_id,school_id,input,reason,requester_id,status,reviewer_id,decided_at)
VALUES($1,$2,$3,$4,jsonb_build_object('schoolId',$4::uuid::text,'status','ACTIVE','expectedVersion',$5::int),'Test',$6,'APPROVED',$7,now())`,
			a.RequestID, template, environment, school, version, requester, reviewer)
		exec(`INSERT INTO internal_tool.executions(id,request_id,operator_id,status) VALUES($1,$2,$3,'RUNNING')`, a.ExecutionID, a.RequestID, requester)
		return a
	}
	directory := func(_ context.Context, _ []string) (map[string]workflow.SchoolRecord, error) {
		return map[string]workflow.SchoolRecord{tenant: {ID: tenant, Code: ref, Name: "School", Status: "ACTIVE", Version: 1}}, nil
	}
	service, err := provisioning.New(db, project, nil, directory)
	if err != nil {
		t.Fatal(err)
	}
	registry := &activationRegistry{tenant: platformregistry.Tenant{
		ProjectId: project, TenantId: tenant, ExternalReference: ref, Status: "DISABLED", Version: 1, SessionGeneration: 1,
	}, loseResponse: true}
	first := approval(tenant, 1)
	for _, invalid := range []provisioning.ActivationApproval{approval(uuid.NewString(), 1), approval(tenant, 2)} {
		if err = service.Activate(ctx, registry, tenant, invalid); !errors.Is(err, provisioning.ErrConflict) {
			t.Fatal("unrelated approval accepted", err)
		}
	}
	mismatch := first
	mismatch.RequestID = uuid.NewString()
	if err = service.Activate(ctx, registry, tenant, mismatch); !errors.Is(err, provisioning.ErrConflict) || registry.reads != 0 {
		t.Fatal("mismatched execution contacted Registry", err)
	}
	// Both approvals observe the same disabled Registry state before either
	// can claim provisioning. Only one may dispatch the mutation.
	competing := approval(tenant, 1)
	registry.arrivals = make(chan struct{}, 2)
	registry.release = make(chan struct{})
	type outcome struct {
		approval provisioning.ActivationApproval
		err      error
	}
	results := make(chan outcome, 2)
	for _, candidate := range []provisioning.ActivationApproval{first, competing} {
		go func(a provisioning.ActivationApproval) {
			results <- outcome{a, service.Activate(ctx, registry, tenant, a)}
		}(candidate)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-registry.arrivals:
		case <-ctx.Done():
			t.Fatal("concurrent activation did not reach the barrier", ctx.Err())
		}
	}
	close(registry.release)
	successfulClaims, conflicts := 0, 0
	for i := 0; i < 2; i++ {
		select {
		case result := <-results:
			switch {
			case errors.Is(result.err, provisioning.ErrUnavailable):
				successfulClaims++
				first = result.approval
			case errors.Is(result.err, provisioning.ErrConflict):
				conflicts++
			default:
				t.Fatal("unexpected concurrent activation outcome", result.err)
			}
		case <-ctx.Done():
			t.Fatal("concurrent activation did not finish", ctx.Err())
		}
	}
	registry.arrivals, registry.release = nil, nil
	if successfulClaims != 1 || conflicts != 1 || registry.changes != 1 {
		t.Fatal("multiple activation claims", successfulClaims, conflicts, registry.changes)
	}
	second := approval(tenant, 1)
	if err = service.Activate(ctx, registry, tenant, second); !errors.Is(err, provisioning.ErrConflict) || registry.changes != 1 {
		t.Fatal("running execution was displaced", err)
	}
	exec(`UPDATE internal_tool.executions SET status='UNKNOWN',finished_at=now() WHERE id=$1`, first.ExecutionID)
	if err = service.Activate(ctx, registry, tenant, second); err != nil || registry.changes != 1 {
		t.Fatal("recovery did not reconcile", err, registry.changes)
	}
	var stage, owner string
	if err = db.QueryRowContext(ctx, `SELECT stage,activation_execution_id::text FROM internal_tool.tenant_provisioning
WHERE project_id=$1 AND tenant_id=$2`, project, tenant).Scan(&stage, &owner); err != nil || stage != provisioning.Activated || owner != second.ExecutionID {
		t.Fatal("incorrect activation ownership", stage, owner, err)
	}
}
