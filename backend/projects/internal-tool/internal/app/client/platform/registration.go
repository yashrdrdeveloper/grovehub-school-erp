package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/services/provisioning"
	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/generated/registry"
	core "grovehub/libs/core/gateway"
)

type RegistrationConfig struct{Origin,ProjectID,TenantID,KeyID,PrivateKey string}

func NewRegistration(c RegistrationConfig)(provisioning.Registrar,error){
	origin,err:=url.Parse(c.Origin)
	if err!=nil||origin.Hostname()==""||origin.User!=nil||origin.Opaque!=""||origin.RawQuery!=""||origin.ForceQuery||origin.Fragment!=""||origin.RawPath!=""||(origin.Path!=""&&origin.Path!="/")||
		(origin.Scheme!="https"&&!(origin.Scheme=="http"&&(origin.Hostname()=="127.0.0.1"||origin.Hostname()=="::1")))||!canonicalID(c.ProjectID)||!canonicalID(c.TenantID)||c.KeyID==""{
		return nil,errors.New("invalid School registration configuration")
	}
	key,err:=base64.RawURLEncoding.Strict().DecodeString(c.PrivateKey)
	if err!=nil||len(key)!=ed25519.PrivateKeySize||!bytes.Equal(key,ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])){return nil,errors.New("invalid School registration credential")}
	path:="/school/restricted/registry/schools/"+c.TenantID
	base:=http.DefaultTransport.(*http.Transport).Clone();base.Proxy=nil
	const issuer="internal-tool-school-registration"
	client,err:=core.NewWorkloadHTTPClient(&core.WorkloadTransport{
		Origin:origin,KeyID:c.KeyID,PrivateKey:ed25519.PrivateKey(key),Issuer:issuer,Subject:issuer+":"+c.TenantID,Audience:"school",Base:base,
		Policy:func(r *http.Request)(core.WorkloadClaims,error){
			if r==nil||r.URL==nil||r.Method!="POST"||r.URL.Path!=path||r.URL.RawPath!=""||r.URL.RawQuery!=""||r.URL.ForceQuery||len(r.Header.Values("Cookie"))!=0||len(r.Header.Values("X-GH-Identity-Proof"))!=0{return core.WorkloadClaims{},core.ErrWorkloadDenied}
			return core.WorkloadClaims{Scopes:[]string{"internal.school.registry.register"},TargetScope:"TENANT",TargetProjectID:c.ProjectID,TargetTenantID:c.TenantID,RequestMethod:r.Method,RequestURI:path},nil
		},
	})
	if err!=nil{return nil,err}
	client.Transport=schoolResponseTransport{base:client.Transport}
	cfg:=sdk.NewConfiguration()
	cfg.Servers=sdk.ServerConfigurations{{URL:strings.TrimRight(origin.String(),"/")}}
	cfg.HTTPClient=client
	api:=sdk.NewAPIClient(cfg)
	return func(ctx context.Context,id,code,name string)error{
		if id!=c.TenantID||!validSchoolName(name){return core.ErrWorkloadDenied}
		resp,err:=api.DefaultAPI.RegisterSchool(ctx,id).SchoolRegistrationInput(sdk.SchoolRegistrationInput{Code:code,Name:name}).Execute()
		if resp!=nil&&resp.Body!=nil{defer resp.Body.Close()}
		if err!=nil||resp==nil||resp.StatusCode!=204{return errors.New("School registration unavailable or denied")}
		return nil
	},nil
}
