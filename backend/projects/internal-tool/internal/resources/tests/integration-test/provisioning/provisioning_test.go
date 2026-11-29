package provisioning_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/provisioning"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/resources/migrations"
	coredatabase "grovehub/libs/core/database"
)

type registryFunc func(context.Context,string)(platformregistry.Tenant,error)
func (f registryFunc) Create(ctx context.Context,ref string)(platformregistry.Tenant,error){return f(ctx,ref)}

func TestDurablePreparation(t *testing.T){
	dsn:=os.Getenv("INTERNAL_TOOL_AUTH_TEST_DSN")
	if dsn==""{t.Skip("disposable database required")}
	ctx:=context.Background()
	db,err:=coredatabase.OpenProjectPool(ctx,dsn)
	if err!=nil{t.Fatal(err)}
	defer db.Close()
	var name string
	if err=db.QueryRowContext(ctx,"SELECT current_database()").Scan(&name);err!=nil||name!="internal_test"{t.Fatal("disposable database required")}
	if err=migrations.Apply(ctx,db);err!=nil{t.Fatal(err)}
	project,id:=uuid.NewString(),uuid.NewString()
	ref:="school-"+id
	calls:=0
	remote:=registryFunc(func(_ context.Context,reference string)(platformregistry.Tenant,error){
		calls++
		if calls==1{return platformregistry.Tenant{},errors.New("uncertain response")}
		return platformregistry.Tenant{ProjectId:project,TenantId:id,ExternalReference:reference,Status:"DISABLED",Version:1,SessionGeneration:1},nil
	})
	match:=false
	directory:=func(_ context.Context,ids []string)(map[string]workflow.SchoolRecord,error){
		if len(ids)!=1||ids[0]!=id{t.Fatal("wrong lookup target")}
		if !match{return map[string]workflow.SchoolRecord{},nil}
		return map[string]workflow.SchoolRecord{id:{ID:id,Code:ref,Name:"School",Status:"ACTIVE",Version:1}},nil
	}
	s,err:=provisioning.New(db,project,remote,directory)
	if err!=nil{t.Fatal(err)}
	if _,err=s.Prepare(ctx,ref,"School");err==nil{t.Fatal("uncertain response accepted")}
	var stage string
	if err=db.QueryRowContext(ctx,"SELECT stage FROM internal_tool.tenant_provisioning WHERE project_id=$1 AND external_reference=$2",project,ref).Scan(&stage);err!=nil||stage!=provisioning.Requested{t.Fatal("intent not retained",stage,err)}
	s,err=provisioning.New(db,project,remote,directory)
	if err!=nil{t.Fatal(err)}
	if _,err=s.Prepare(ctx,ref,"Other");!errors.Is(err,provisioning.ErrConflict){t.Fatal("changed input accepted",err)}
	r,err:=s.Prepare(ctx,ref,"School")
	if err!=nil||r.TenantID!=id||r.Stage!=provisioning.TenantCreated{t.Fatal("prepare",r,err)}
	if _,err=s.Verify(ctx,ref);!errors.Is(err,provisioning.ErrConflict){t.Fatal("missing metadata accepted",err)}
	match=true
	r,err=s.Register(ctx,ref,func(_ context.Context,tenant,code,name string)error{
		if tenant!=id||code!=ref||name!="School"{t.Fatal("incorrect frozen metadata")};return nil
	})
	if err!=nil||r.Stage!=provisioning.MetadataVerified{t.Fatal("verify",r,err)}
	r,err=s.Prepare(ctx,ref,"School")
	if err!=nil||r.Stage!=provisioning.MetadataVerified||calls!=2{t.Fatal("replay dispatched",r,err,calls)}
}
