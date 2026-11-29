package audit

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProjectPolicy(t *testing.T) {
	path:=projectPath(testProject)
	policy:=projectPolicy(testProject,path,"audit.project-activity.write")
	r:=httptest.NewRequest(http.MethodPost,path,nil)
	claims,err:=policy(r)
	if err!=nil || claims.TargetProjectID!=testProject || claims.TargetScope!="PROJECT" ||
		claims.TargetTenantID!="" || claims.RequestMethod!="POST" || claims.RequestURI!=path ||
		len(claims.Scopes)!=1 || claims.Scopes[0]!="audit.project-activity.write" { t.Fatal(claims,err) }
	for _,bad:=range []string{projectPath(testTenant),path+"/search",path+"?x=1"} {
		if _,err:=policy(httptest.NewRequest(http.MethodPost,bad,nil));err==nil { t.Fatal("invalid path accepted",bad) }
	}
	r.Header.Set("Cookie","forged")
	if _,err:=policy(r);err==nil { t.Fatal("browser credential accepted") }
}
