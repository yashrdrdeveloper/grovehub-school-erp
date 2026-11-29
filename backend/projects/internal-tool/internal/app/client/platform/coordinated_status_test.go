package platform

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
)

const lifecycleTenant = "20000000-0000-4000-8000-000000000001"
type lifecycleStub struct {
	calls *[]string
	disabled,fail bool
	version int64
}
func(s lifecycleStub)Get(context.Context,string)(platformregistry.Tenant,error){
	*s.calls=append(*s.calls,"read")
	value:=platformregistry.Tenant{TenantId:lifecycleTenant,Status:"ACTIVE",Version:s.version,SessionGeneration:1}
	if s.disabled{value.Status="DISABLED"}
	return value,nil
}
func(s lifecycleStub)ChangeStatus(_ context.Context,_ string,v int64,status string)(platformregistry.Tenant,error){
	*s.calls=append(*s.calls,"platform")
	if s.fail{return platformregistry.Tenant{},errors.New("uncertain")}
	value:=platformregistry.Tenant{TenantId:lifecycleTenant,Status:"ACTIVE",Version:v+1,SessionGeneration:1}
	if status=="DISABLED"{value.Status="DISABLED";value.SessionGeneration=2}
	return value,nil
}
func TestCoordinatedStatus(t *testing.T){
	for _,tc:=range []struct{disabled,failPlatform,failLocal,stale bool;want []string;success bool}{
		{want:[]string{"read","platform","school"},success:true},
		{disabled:true,want:[]string{"read","school","platform"},success:true},
		{failPlatform:true,want:[]string{"read","platform"}},
		{failLocal:true,want:[]string{"read","platform","school"}},
		{disabled:true,failPlatform:true,want:[]string{"read","school","platform"}},
		{disabled:true,failLocal:true,want:[]string{"read","school"}},
		{stale:true,want:[]string{"read"}},
	}{
		calls:=[]string{}
		local:=workflow.SchoolBinding{Validate:func(c workflow.Invocation)bool{
			var raw map[string]any;_ = json.Unmarshal(c.Input,&raw);return len(raw)==4
		},Adapter:func(context.Context,workflow.Invocation)(int,error){
			calls=append(calls,"school");if tc.failLocal{return 409,nil};return 204,nil
		}}
		version:=int64(1);if tc.stale{version=2}
		binding:=coordinateStatus(local,lifecycleTenant,lifecycleStub{calls:&calls,disabled:tc.disabled,fail:tc.failPlatform,version:version})
		expected,next:="ACTIVE","DISABLED";if tc.disabled{expected,next=next,expected}
		raw,_:=json.Marshal(map[string]any{"schoolId":lifecycleTenant,"expectedStatus":expected,"status":next,"expectedVersion":1,"expectedRegistryVersion":1})
		status,err:=binding.Adapter(context.Background(),workflow.Invocation{ExecutionID:lifecycleTenant,Input:raw})
		if !reflect.DeepEqual(calls,tc.want)||(status==204&&err==nil)!=tc.success{t.Fatal(tc,calls,status,err)}
	}
}
