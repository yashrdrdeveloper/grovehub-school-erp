package launcher

import (
	"context"
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/platformhttp"
	core "grovehub/libs/core/gateway"
)

func TestRegistryAuditSigning(t *testing.T) {
	const project = "11111111-1111-4111-8111-111111111111"
	const tenant = "22222222-2222-4222-8222-222222222222"
	const path = "/audit/restricted/search"
	pub,priv,err := ed25519.GenerateKey(nil)
	if err != nil { t.Fatal(err) }
	origin,_ := url.Parse("https://platform.example")
	c := AuditRegistryConfig{Origin:origin,ProjectID:project,Audience:"platform",Issuer:"audit",Subject:"audit",KeyID:"audit-key",PrivateKey:priv,
		ResolveTenant:func(_ context.Context,proof string)(string,error){
			if proof != "secret" { return "",core.ErrWorkloadDenied }
			return tenant,nil
		},
		Base:captureRegistryRequest(func(r *http.Request)(*http.Response,error){
			v := core.Ed25519Credentials{Keys:map[string]core.TrustedWorkloadKey{"audit-key":{PublicKey:pub,Issuer:"audit",Subject:"audit",Scopes:[]string{"audit.search"}}}}
			claims,err := v.VerifyCredential(r.Context(),strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer "))
			if err != nil || claims.TargetScope != "TENANT" || claims.TargetProjectID != project ||
				claims.TargetTenantID != tenant || claims.RequestMethod != "POST" || claims.RequestURI != path ||
				r.Header.Get("X-GH-Identity-Proof") != "secret" || r.Header.Get("Cookie") != "" || r.Header.Get("X-GH-Project-ID") != "" {
				t.Fatal("invalid signed request",err)
			}
			return &http.Response{StatusCode:200,Header:make(http.Header),Body:http.NoBody},nil
		}),
	}
	client,err := NewRegistryAuditClient(c)
	if err != nil { t.Fatal(err) }
	req:=httptest.NewRequest("POST",origin.String()+path,nil)
	req.RequestURI=""
	req=req.WithContext(platformhttp.WithIdentityProof(req.Context(),"secret"))
	req.Header.Set("Cookie","forged")
	req.Header.Set("X-GH-Project-ID","forged")
	resp,err:=client.Do(req)
	if err != nil { t.Fatal(err) }
	resp.Body.Close()
	for _,tc:=range []struct{method,path,proof string}{
		{"POST",path,""},{"POST",path,"bad"},{"GET",path,"secret"},
		{"POST",path+"?x=1","secret"},{"POST",path+"?","secret"},{"POST","/identity/restricted/accounts/search","secret"},
	}{
		r:=httptest.NewRequest(tc.method,tc.path,nil)
		r=r.WithContext(platformhttp.WithIdentityProof(r.Context(),tc.proof))
		if _,err:=registryAuditPolicy(c)(r);err==nil {t.Fatal("unexpected signed request",tc)}
	}
}
