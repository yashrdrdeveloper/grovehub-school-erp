package restricted

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/client/tenant"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/repository"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/services/registry/internal/app/services"
	core "grovehub/libs/core/gateway"
)

const RegistrationPattern = "POST /school/restricted/registry/schools/{schoolId}"
const registrationIssuer = "internal-tool-school-registration"
const registrationScope = "internal.school.registry.register"

var registrationCode = regexp.MustCompile("^[a-z][a-z0-9_-]{1,63}$")

func NewRegistration(db *sql.DB, config tenant.Config, raw, readRaw, renameRaw, statusRaw string)(http.HandlerFunc,error){
	if strings.TrimSpace(raw)==""{return func(w http.ResponseWriter,_ *http.Request){w.WriteHeader(403)},nil}
	client,err:=tenant.New(config)
	if err!=nil||db==nil{return nil,errors.New("invalid registration dependencies")}
	var keys []core.WorkloadKeyConfig
	d:=json.NewDecoder(strings.NewReader(raw));d.DisallowUnknownFields()
	var extra any
	if len(raw)>256*1024||d.Decode(&keys)!=nil||d.Decode(&extra)!=io.EOF||len(keys)==0||len(keys)>100{return nil,errors.New("invalid registration keys")}
	ids:=map[string]bool{config.KeyID:true}
	pub:=map[string]bool{}
	private,err:=base64.RawURLEncoding.Strict().DecodeString(config.PrivateKey)
	if err!=nil||len(private)!=64{return nil,errors.New("invalid verifier key")}
	pub[base64.RawURLEncoding.EncodeToString(private[32:])]=true
	reserve:=func(k core.WorkloadKeyConfig){ids[k.KeyID]=true;pub[k.PublicKey]=true}
	var readers []Grant
	if strings.TrimSpace(readRaw)!=""&&json.Unmarshal([]byte(readRaw),&readers)!=nil{return nil,errors.New("invalid read grants")}
	for _,g:=range readers{reserve(g.Key)}
	for _,other:=range []string{renameRaw,statusRaw}{
		var list []core.WorkloadKeyConfig
		if strings.TrimSpace(other)!=""&&json.Unmarshal([]byte(other),&list)!=nil{return nil,errors.New("invalid mutation grants")}
		for _,k:=range list{reserve(k)}
	}
	for _,k:=range keys{
		if k.Issuer!=registrationIssuer||!strings.HasPrefix(k.Subject,registrationIssuer+":")||!services.ValidID(strings.TrimPrefix(k.Subject,registrationIssuer+":"))||k.AllowDelegation||len(k.Scopes)!=1||k.Scopes[0]!=registrationScope||ids[k.KeyID]||pub[k.PublicKey]{return nil,errors.New("invalid or reused registration credential")}
		reserve(k)
	}
	credentials,err:=core.NewEd25519Credentials(keys)
	if err!=nil{return nil,err}
	verifier:=core.ScopedWorkloadVerifier{Credentials:credentials,Audience:"school",Routes:map[string]core.RoutePolicy{RegistrationPattern:{Scope:registrationScope}}}
	return func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Cache-Control","no-store")
		id:=r.PathValue("schoolId")
		path:="/school/restricted/registry/schools/"+id
		if !services.ValidID(id)||r.Method!=http.MethodPost||r.URL.Path!=path||r.URL.RawPath!=""||r.URL.RawQuery!=""||r.URL.ForceQuery||len(r.Header.Values("Cookie"))!=0||len(r.Header.Values("X-GH-Identity-Proof"))!=0{w.WriteHeader(403);return}
		ctx,err:=verifier.VerifyWorkload(r.Context(),r)
		if err!=nil{w.WriteHeader(403);return}
		claims,ok:=core.WorkloadFrom(ctx)
		if !ok||claims.Subject!=registrationIssuer+":"+id||len(claims.Scopes)!=1||claims.Scopes[0]!=registrationScope||
			claims.TargetScope!="TENANT"||claims.TargetProjectID!=config.ProjectID||claims.TargetTenantID!=id||claims.RequestMethod!=r.Method||claims.RequestURI!=path||claims.ActorGID!=""||claims.TenantID!=""||claims.SessionID!=""{w.WriteHeader(403);return}
		var input struct{Code string `json:"code"`;Name string `json:"name"`}
		decoder:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096));decoder.DisallowUnknownFields()
		var extra any
		if decoder.Decode(&input)!=nil||decoder.Decode(&extra)!=io.EOF||!registrationCode.MatchString(input.Code)||!services.ValidName(input.Name){w.WriteHeader(400);return}
		probe,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
		err=services.Register(probe,db,client,id,input.Code,input.Name)
		switch {
		case err==nil:w.WriteHeader(204)
		case errors.Is(err,tenant.ErrDenied):w.WriteHeader(403)
		case errors.Is(err,repository.ErrConflict):w.WriteHeader(409)
		default:w.WriteHeader(503)
		}
	},nil
}
