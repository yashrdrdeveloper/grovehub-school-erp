package provisioning

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
)

type ActivationRegistry interface {
	Get(context.Context,string)(platformregistry.Tenant,error)
	ChangeStatus(context.Context,string,int64,string)(platformregistry.Tenant,error)
}

// Activate is called only by the configured approval adapter after the durable
// workflow execution claim. The execution FK ties preparation to the audit trail.
func (s *Service) Activate(ctx context.Context, registry ActivationRegistry, tenantID, executionID string) error {
	if registry==nil||s.directory==nil||!validID(tenantID)||!validID(executionID){return ErrInvalid}
	var reference string
	err:=s.db.QueryRowContext(ctx,`SELECT external_reference FROM internal_tool.tenant_provisioning WHERE project_id=$1 AND tenant_id=$2`,s.projectID,tenantID).Scan(&reference)
	if errors.Is(err,sql.ErrNoRows){return ErrConflict}
	if err!=nil{return err}
	r,err:=s.read(ctx,reference)
	if err!=nil{return err}
	if r.Stage!=MetadataVerified&&r.Stage!=Activating{return ErrConflict}
	rows,err:=s.directory(ctx,[]string{tenantID})
	if err!=nil{return err}
	row:=rows[tenantID]
	if row.ID!=tenantID||row.Code!=r.Reference||row.Name!=r.Name||row.Status!="ACTIVE"||row.Version!=1{return ErrConflict}
	before,err:=registry.Get(ctx,tenantID)
	if err!=nil{return err}
	if before.ProjectId!=s.projectID||before.TenantId!=tenantID||before.ExternalReference!=reference||before.SessionGeneration!=1{return ErrConflict}
	initial:=string(before.Status)=="DISABLED"&&before.Version==1
	recovered:=string(before.Status)=="ACTIVE"&&before.Version==2&&r.Stage==Activating
	if !initial&&!recovered{return ErrConflict}
	if r.Stage==MetadataVerified{
		result,err:=s.db.ExecContext(ctx,`UPDATE internal_tool.tenant_provisioning SET stage='ACTIVATING',activation_execution_id=$3,updated_at=now()
WHERE project_id=$1 AND tenant_id=$2 AND stage='METADATA_VERIFIED'`,s.projectID,tenantID,executionID)
		if err!=nil{return err}
		count,err:=result.RowsAffected()
		if err!=nil{return err}
		if count!=1{return ErrConflict}
	}
	if initial{
		after,err:=registry.ChangeStatus(ctx,tenantID,1,"ACTIVE")
		if err!=nil{
			// No blind second mutation. A later approved execution reconciles.
			return ErrUnavailable
		}
		if after.ProjectId!=s.projectID||after.TenantId!=tenantID||after.ExternalReference!=reference||string(after.Status)!="ACTIVE"||after.Version!=2||after.SessionGeneration!=1{return ErrUnavailable}
	}
	result,err:=s.db.ExecContext(ctx,`UPDATE internal_tool.tenant_provisioning SET stage='ACTIVATED',updated_at=now()
WHERE project_id=$1 AND tenant_id=$2 AND stage='ACTIVATING'`,s.projectID,tenantID)
	if err!=nil{return err}
	count,err:=result.RowsAffected()
	if err!=nil{return err}
	if count!=1{return ErrUnavailable}
	return nil
}
