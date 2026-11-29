package provisioning

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
)

type ActivationRegistry interface {
	Get(context.Context, string) (platformregistry.Tenant, error)
	ChangeStatus(context.Context, string, int64, string) (platformregistry.Tenant, error)
}

// ActivationApproval identifies the immutable deployment binding and the
// claimed execution. The database, not the caller, supplies approval evidence.
type ActivationApproval struct {
	ExecutionID, RequestID, TemplateID, EnvironmentCode, OperatorIDs string
}

const approvedActivation = `SELECT EXISTS (
	SELECT 1
	FROM internal_tool.executions e
	JOIN internal_tool.approval_requests a ON a.id=e.request_id
	JOIN internal_tool.api_templates t ON t.id=a.template_id
	JOIN internal_tool.environments env ON env.id=a.environment_id
	JOIN internal_tool.operators requester ON requester.id=a.requester_id
	JOIN internal_tool.operators reviewer ON reviewer.id=a.reviewer_id
	JOIN internal_tool.operators executor ON executor.id=e.operator_id
	WHERE e.id=$1 AND a.id=$2 AND a.template_id=$3 AND env.code=$4
	AND a.school_id=$5::uuid AND e.status='RUNNING' AND a.status='APPROVED'
	AND a.requester_id<>a.reviewer_id AND reviewer.persona='L2'
	AND requester.status='ACTIVE' AND reviewer.status='ACTIVE' AND executor.status='ACTIVE'
	AND (e.operator_id=a.requester_id OR executor.persona='L2')
	AND requester.id::text=ANY(string_to_array($7,','))
	AND reviewer.id::text=ANY(string_to_array($7,','))
	AND executor.id::text=ANY(string_to_array($7,','))
	AND t.scope='SCHOOL' AND t.method='PATCH' AND t.headers='{}'::jsonb
	AND replace(t.endpoint,'${schoolId}',$5::uuid::text)=
		'/registry/restricted/projects/'||$6::uuid::text||'/tenants/'||$5::uuid::text||'/status'
	AND a.input=jsonb_build_object('schoolId',$5::uuid::text,'status','ACTIVE','expectedVersion',1)
)`

func (s *Service) verifyApproval(ctx context.Context, tenantID string, approval ActivationApproval) error {
	var approved bool
	err := s.db.QueryRowContext(ctx, approvedActivation, approval.ExecutionID, approval.RequestID,
		approval.TemplateID, approval.EnvironmentCode, tenantID, s.projectID, approval.OperatorIDs).Scan(&approved)
	if err != nil {
		return err
	}
	if !approved {
		return ErrConflict
	}
	return nil
}

// Activate persists ownership before mutating Registry. Recovery needs a new
// approved execution and cannot take over a still-running execution.
func (s *Service) Activate(ctx context.Context, registry ActivationRegistry, tenantID string, approval ActivationApproval) error {
	if registry == nil || s.directory == nil || !validID(tenantID) ||
		!validID(approval.ExecutionID) || !validID(approval.RequestID) ||
		!validID(approval.TemplateID) || !codePattern.MatchString(approval.EnvironmentCode) {
		return ErrInvalid
	}
	if err := s.verifyApproval(ctx, tenantID, approval); err != nil {
		return err
	}

	var reference, previousOwner string
	err := s.db.QueryRowContext(ctx, `SELECT external_reference,COALESCE(activation_execution_id::text,'') FROM internal_tool.tenant_provisioning
WHERE project_id=$1 AND tenant_id=$2`, s.projectID, tenantID).Scan(&reference, &previousOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	r, err := s.read(ctx, reference)
	if err != nil {
		return err
	}
	if r.Stage != MetadataVerified && r.Stage != Activating {
		return ErrConflict
	}

	rows, err := s.directory(ctx, []string{tenantID})
	if err != nil {
		return err
	}
	row := rows[tenantID]
	if row.ID != tenantID || row.Code != r.Reference || row.Name != r.Name || row.Status != "ACTIVE" || row.Version != 1 {
		return ErrConflict
	}

	before, err := registry.Get(ctx, tenantID)
	if err != nil {
		return err
	}
	if before.ProjectId != s.projectID || before.TenantId != tenantID || before.ExternalReference != reference || before.SessionGeneration != 1 {
		return ErrConflict
	}
	initial := string(before.Status) == "DISABLED" && before.Version == 1
	recovered := string(before.Status) == "ACTIVE" && before.Version == 2 && r.Stage == Activating
	if !initial && !recovered {
		return ErrConflict
	}

	// The stage predicate and previous execution status serialize competing
	// approvals. A repeated invocation of the same execution cannot dispatch.
	result, err := s.db.ExecContext(ctx, `UPDATE internal_tool.tenant_provisioning p
SET stage='ACTIVATING',activation_execution_id=$3,updated_at=now()
WHERE project_id=$1 AND tenant_id=$2 AND stage=$4
AND COALESCE(activation_execution_id::text,'')=$5
AND EXISTS (SELECT 1 FROM internal_tool.executions WHERE id=$3 AND status='RUNNING')
AND (stage='METADATA_VERIFIED' OR (
	activation_execution_id<>$3 AND EXISTS (
		SELECT 1 FROM internal_tool.executions previous
		WHERE previous.id=p.activation_execution_id AND previous.status IN ('FAILED','UNKNOWN')
	)
))`, s.projectID, tenantID, approval.ExecutionID, r.Stage, previousOwner)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrConflict
	}
	if err := s.verifyApproval(ctx, tenantID, approval); err != nil {
		return err
	}

	if initial {
		after, err := registry.ChangeStatus(ctx, tenantID, 1, "ACTIVE")
		if err != nil {
			// A later approved execution reads Registry before deciding whether
			// another mutation is necessary.
			return ErrUnavailable
		}
		if after.ProjectId != s.projectID || after.TenantId != tenantID || after.ExternalReference != reference ||
			string(after.Status) != "ACTIVE" || after.Version != 2 || after.SessionGeneration != 1 {
			return ErrUnavailable
		}
	}

	result, err = s.db.ExecContext(ctx, `UPDATE internal_tool.tenant_provisioning SET stage='ACTIVATED',updated_at=now()
WHERE project_id=$1 AND tenant_id=$2 AND stage='ACTIVATING' AND activation_execution_id=$3`,
		s.projectID, tenantID, approval.ExecutionID)
	if err != nil {
		return err
	}
	count, err = result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrUnavailable
	}
	return nil
}
