package workflow

import (
 "context"
 "strings"
 "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/entity"
)
type ReconcileInput struct{
 Outcome string `json:"outcome"`
 Evidence string `json:"evidence"`
}
func(s *Service) Reconcile(ctx context.Context,actor entity.Operator,id string,in ReconcileInput)(entity.Reconciliation,error){
 if actor.Persona!=entity.L2{return entity.Reconciliation{},ErrForbidden}
 in.Evidence=strings.TrimSpace(in.Evidence)
 if !validID(id)||len(in.Evidence)==0||len(in.Evidence)>1000||(in.Outcome!="CONFIRMED_SUCCEEDED"&&in.Outcome!="CONFIRMED_FAILED"&&in.Outcome!="UNRESOLVED"){return entity.Reconciliation{},ErrInvalid}
 a,err:=s.repo.Get(ctx,actor,id);if err!=nil{return entity.Reconciliation{},err}
 if err=s.checkReconciliationScope(ctx,actor,a);err!=nil{return entity.Reconciliation{},err}
 return s.repo.Reconcile(ctx,actor,id,in.Outcome,in.Evidence)
}
func(s *Service) Reconciliation(ctx context.Context,actor entity.Operator,id string)(entity.Reconciliation,error){
 if !validID(id){return entity.Reconciliation{},ErrInvalid}
 return s.repo.Reconciliation(ctx,actor,id)
}


// Reconciliation changes durable execution evidence. An L2 persona alone
// does not authorize evidence changes for a school-bound execution.
// Directory status is intentionally not required: recovery must remain
// possible when the school is disabled or its directory is unavailable.
func(s *Service) checkReconciliationScope(ctx context.Context,actor entity.Operator,a entity.Approval)error{
 if actor.Persona!=entity.L2{return ErrForbidden}
 if a.SchoolID==nil{return nil}
 env,err:=s.repo.Environment(ctx,a.EnvironmentID);if err!=nil{return err}
 binding,ok:=s.schoolBindings[SchoolBindingKey{env.Code,a.TemplateID,*a.SchoolID}]
 if !ok||!allowedOperator(binding.Reviewers,actor.ID){return ErrForbidden}
 return nil
}
