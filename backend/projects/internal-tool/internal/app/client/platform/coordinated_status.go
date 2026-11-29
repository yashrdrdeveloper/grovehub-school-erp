package platform

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
)

type tenantLifecycle interface {
	Get(context.Context,string)(platformregistry.Tenant,error)
	ChangeStatus(context.Context,string,int64,string)(platformregistry.Tenant,error)
}

// CoordinatedStatusBindings is the deployed lifecycle adapter. Both versions
// are frozen in the approval; no runtime discovery silently changes a precondition.
func CoordinatedStatusBindings(c SchoolConfig, config platformregistry.Config) (map[workflow.SchoolBindingKey]workflow.SchoolBinding,error) {
	registry,err:=platformregistry.New(config)
	if err!=nil{return nil,err}
	bindings,err:=StatusBindings(c)
	if err!=nil{return nil,err}
	for key,binding:=range bindings {
		bindings[key]=coordinateStatus(binding,c.SchoolID,registry)
	}
	return bindings,nil
}

func coordinateStatus(binding workflow.SchoolBinding, tenantID string, registry tenantLifecycle) workflow.SchoolBinding {
	local:=binding.Adapter
	validate:=binding.Validate
	decode:=func(call workflow.Invocation)(workflow.Invocation,int64,string,string,bool){
		var raw map[string]json.RawMessage
		if json.Unmarshal(call.Input,&raw)!=nil || len(raw)!=5 {return call,0,"","",false}
		var version int64
		var expected,next string
		if json.Unmarshal(raw["expectedRegistryVersion"],&version)!=nil || version<1 || version==math.MaxInt64 ||
			json.Unmarshal(raw["expectedStatus"],&expected)!=nil || json.Unmarshal(raw["status"],&next)!=nil {return call,0,"","",false}
		delete(raw,"expectedRegistryVersion")
		var err error
		call.Input,err=json.Marshal(raw)
		return call,version,expected,next,err==nil&&validate(call)
	}
	binding.Validate=func(call workflow.Invocation)bool{_,_,_,_,ok:=decode(call);return ok}
	binding.Adapter=func(ctx context.Context,call workflow.Invocation)(int,error){
		localCall,version,expected,next,ok:=decode(call)
		if !ok || !canonicalID(call.ExecutionID){return http.StatusBadRequest,nil}
		before,err:=registry.Get(ctx,tenantID)
		if err!=nil{return 0,err}
		if before.TenantId!=tenantID||before.Version!=version||string(before.Status)!=expected{return http.StatusConflict,nil}
		change:=func()error{
			after,err:=registry.ChangeStatus(ctx,tenantID,version,next)
			if err!=nil{return err}
			generation:=before.SessionGeneration
			if next=="DISABLED"{generation++}
			if after.TenantId!=tenantID||after.Version!=version+1||string(after.Status)!=next||after.SessionGeneration!=generation{return errors.New("invalid lifecycle acknowledgment")}
			return nil
		}
		if next=="DISABLED"{
			// Revoke technical access first. A failed second leg is UNKNOWN
			// because the first leg may already have committed.
			if err:=change();err!=nil{return 0,err}
			status,err:=local(ctx,localCall)
			if err!=nil||status!=http.StatusNoContent{return 0,errors.New("technical access revoked; business status requires reconciliation")}
			return http.StatusNoContent,nil
		}
		// Never enable technical access until the owning project has accepted
		// its local metadata transition.
		status,err:=local(ctx,localCall)
		if err!=nil||status!=http.StatusNoContent{return status,err}
		if err:=change();err!=nil{return 0,errors.New("business status changed; technical activation requires reconciliation")}
		return http.StatusNoContent,nil
	}
	return binding
}
