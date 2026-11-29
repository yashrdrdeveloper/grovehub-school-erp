package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/provisioning"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
)

func ActivationBindings(c SchoolConfig, config platformregistry.Config, deps ActivationDependencies)(map[workflow.SchoolBindingKey]workflow.SchoolBinding,error){
	if !canonicalID(c.TemplateID)||!canonicalID(c.SchoolID)||!regexp.MustCompile("^[a-z][a-z0-9_-]{1,63}$").MatchString(c.EnvironmentCode)||deps.Directory==nil{return nil,errors.New("invalid activation binding")}
	operators:=strings.Split(c.OperatorIDs,",")
	if len(operators)>100{return nil,errors.New("invalid activation operators")}
	for _,id:=range operators{if !canonicalID(id){return nil,errors.New("invalid activation operator")}}
	registry,err:=platformregistry.New(config)
	if err!=nil{return nil,err}
	service,err:=provisioning.New(deps.DB,config.ProjectID,nil,deps.Directory)
	if err!=nil{return nil,err}
	path:="/registry/restricted/projects/"+config.ProjectID+"/tenants/"+c.SchoolID+"/status"
	validate:=func(call workflow.Invocation)bool{
		if call.SchoolID==nil||*call.SchoolID!=c.SchoolID||call.Method!="PATCH"||call.Path!=path||len(call.Headers)!=0{return false}
		var raw map[string]json.RawMessage
		if json.Unmarshal(call.Input,&raw)!=nil||len(raw)!=3{return false}
		var id,status string
		var version int64
		return json.Unmarshal(raw["schoolId"],&id)==nil&&id==c.SchoolID&&json.Unmarshal(raw["status"],&status)==nil&&status=="ACTIVE"&&json.Unmarshal(raw["expectedVersion"],&version)==nil&&version==1
	}
	adapter:=func(ctx context.Context,call workflow.Invocation)(int,error){
		if !validate(call)||!canonicalID(call.ExecutionID){return http.StatusBadRequest,nil}
		err:=service.Activate(ctx, registry, c.SchoolID, provisioning.ActivationApproval{
			ExecutionID: call.ExecutionID, RequestID: call.RequestID, TemplateID: c.TemplateID,
			EnvironmentCode: c.EnvironmentCode, OperatorIDs: c.OperatorIDs,
		})
		if errors.Is(err,provisioning.ErrConflict){return http.StatusConflict,nil}
		if err!=nil{return 0,err}
		return http.StatusNoContent,nil
	}
	return map[workflow.SchoolBindingKey]workflow.SchoolBinding{{EnvironmentCode:c.EnvironmentCode,TemplateID:c.TemplateID,SchoolID:c.SchoolID}:{Adapter:adapter,Validate:validate,Operators:operators,Mutation:true,Lifecycle:true}},nil
}
