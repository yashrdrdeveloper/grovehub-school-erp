package audit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/app/entity"
)

const testProject = "e93696cc-15f0-4e06-9577-0d5cfc2a83c8"
const testTenant = "e93696cc-15f0-4e06-9577-0d5cfc2a83c9"

func TestReceiptInput(t *testing.T) {
	for _, tc := range []struct{ project, tenant, op string; valid bool }{
		{testProject,testTenant,"",true},{testProject,testTenant,"DISABLE",true},
		{"",testTenant,"",false},{testProject,"","",false},{testProject,"invalid","",false},
		{"00000000-0000-0000-0000-000000000000",testTenant,"",false},
		{testProject,testTenant,"INVALID\n",false},
	} {
		in, ok := (ReceiptSearchInput{PageRequest: entity.PageRequest{}, ProjectID: tc.project, TenantID: tc.tenant, Operation: tc.op}).Normalize()
		if ok != tc.valid || in.PageNumber != 1 || in.RowSize != 25 { t.Fatal(tc,in,ok) }
	}
}

func TestReceiptPolicyBindsScope(t *testing.T) {
	path := "/audit/restricted/projects/"+testProject+"/tenants/"+testTenant+"/mutation-receipts/search"
	r := httptest.NewRequest(http.MethodPost,path,nil)
	claims, err := receiptReadPolicy(r)
	if err != nil || claims.TargetScope != "TENANT" || claims.TargetProjectID != testProject ||
		claims.TargetTenantID != testTenant || claims.RequestMethod != "POST" || claims.RequestURI != path ||
		len(claims.Scopes) != 1 || claims.Scopes[0] != "audit.receipt.read" { t.Fatal(claims,err) }
	for _, bad := range []string{"/audit/restricted/school-mutation-receipts/search",path+"?x=1",path+"/extra"} {
		if _,err := receiptReadPolicy(httptest.NewRequest(http.MethodPost,bad,nil)); err == nil { t.Fatal("invalid path accepted",bad) }
	}
	r.Header.Set("Cookie","untrusted")
	if _,err := receiptReadPolicy(r); err == nil { t.Fatal("cookie accepted") }
}
