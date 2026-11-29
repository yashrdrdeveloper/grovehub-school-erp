// Package provisioningadmin exposes explicit deployment-only preparation commands.
package provisioningadmin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platform"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/client/platformregistry"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/provisioning"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/workflow"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/resources/migrations"
	coredatabase "grovehub/libs/core/database"
)

func Run(args []string, output io.Writer) error {
	if len(args)==0 || !((args[0]=="prepare-tenant" && len(args)==3)||((args[0]=="verify-tenant"||args[0]=="register-tenant") && len(args)==2)){
		return errors.New("usage: internal-tool prepare-tenant CODE NAME | register-tenant CODE | verify-tenant CODE")
	}
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	db,err:=coredatabase.OpenProjectPool(ctx,os.Getenv("INTERNAL_TOOL_DATABASE_URL"))
	if err!=nil{return err}
	defer db.Close()
	if err=migrations.Check(ctx,db);err!=nil{return err}
	projectID:=os.Getenv("INTERNAL_TOOL_PROVISION_PROJECT_ID")
	var registry provisioning.Registry
	var directory workflow.Directory
	if args[0]=="prepare-tenant" {
		registry,err=platformregistry.New(platformregistry.Config{
			Origin:os.Getenv("INTERNAL_TOOL_PROVISION_ORIGIN"),ProjectID:projectID,
			Audience:os.Getenv("INTERNAL_TOOL_PROVISION_AUDIENCE"),Issuer:os.Getenv("INTERNAL_TOOL_PROVISION_ISSUER"),
			Subject:os.Getenv("INTERNAL_TOOL_PROVISION_SUBJECT"),KeyID:os.Getenv("INTERNAL_TOOL_PROVISION_KEY_ID"),
			PrivateKey:os.Getenv("INTERNAL_TOOL_PROVISION_PRIVATE_KEY"),
		})
	}else{
		directory,err=platform.NewDirectory(platform.DirectoryConfig{
			Origin:os.Getenv("INTERNAL_TOOL_DIRECTORY_ORIGIN"),KeyID:os.Getenv("INTERNAL_TOOL_DIRECTORY_KEY_ID"),
			PrivateKey:os.Getenv("INTERNAL_TOOL_DIRECTORY_PRIVATE_KEY"),ReaderID:os.Getenv("INTERNAL_TOOL_DIRECTORY_READER_ID"),
		})
	}
	if err!=nil{return err}
	service,err:=provisioning.New(db,projectID,registry,directory)
	if err!=nil{return err}
	var record provisioning.Record
	switch args[0] {
	case "prepare-tenant":
		record,err=service.Prepare(ctx,args[1],args[2])
	case "register-tenant":
		registrar,configErr:=platform.NewRegistration(platform.RegistrationConfig{
			Origin:os.Getenv("INTERNAL_TOOL_DIRECTORY_ORIGIN"),ProjectID:projectID,
			TenantID:os.Getenv("INTERNAL_TOOL_REGISTRATION_TENANT_ID"),
			KeyID:os.Getenv("INTERNAL_TOOL_REGISTRATION_KEY_ID"),PrivateKey:os.Getenv("INTERNAL_TOOL_REGISTRATION_PRIVATE_KEY"),
		})
		if configErr!=nil{return configErr}
		if os.Getenv("INTERNAL_TOOL_REGISTRATION_KEY_ID")==os.Getenv("INTERNAL_TOOL_DIRECTORY_KEY_ID")||
			os.Getenv("INTERNAL_TOOL_REGISTRATION_PRIVATE_KEY")==os.Getenv("INTERNAL_TOOL_DIRECTORY_PRIVATE_KEY")||
			os.Getenv("INTERNAL_TOOL_REGISTRATION_KEY_ID")==os.Getenv("INTERNAL_TOOL_PROVISION_KEY_ID")||
			os.Getenv("INTERNAL_TOOL_REGISTRATION_PRIVATE_KEY")==os.Getenv("INTERNAL_TOOL_PROVISION_PRIVATE_KEY"){
			return errors.New("registration requires independent credentials")
		}
		record,err=service.Register(ctx,args[1],registrar)
	case "verify-tenant":
		record,err=service.Verify(ctx,args[1])
	}
	if err!=nil{return err}
	return json.NewEncoder(output).Encode(record)
}
