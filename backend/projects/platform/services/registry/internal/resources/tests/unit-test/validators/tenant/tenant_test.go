package tenant_test

import (
	"math"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	validatorimpl "grovehub/services/registry/internal/app/validators/tenant/impl"
)

func TestTenantRules(t *testing.T) {
	validator := validatorimpl.NewTenantValidator()
	const projectID = "10000000-0000-4000-8000-000000000001"
	const tenantID = "20000000-0000-4000-8000-000000000001"
	get := dto.GetRequest{Params: dto.Params{ProjectID: projectID, TenantID: tenantID}}
	if _, err := coreannotation.Process(get, validator.GetRules()); err != nil {
		t.Fatalf("canonical IDs rejected: %v", err)
	}
	create := dto.CreateRequest{Params: dto.ProjectParams{ProjectID: projectID}, RequestBody: dto.CreateInput{ExternalReference: "ref-1"}}
	if _, err := coreannotation.Process(create, validator.CreateRules()); err != nil {
		t.Fatalf("canonical external reference rejected: %v", err)
	}
	create.RequestBody.ExternalReference = " padded "
	if _, err := coreannotation.Process(create, validator.CreateRules()); err == nil {
		t.Fatal("noncanonical external reference accepted")
	}
	for _, version := range []int64{0, -1, math.MaxInt64} {
		request := dto.StatusRequest{Params: get.Params, RequestBody: dto.StatusInput{ExpectedVersion: version, Status: status.Active}}
		if _, err := coreannotation.Process(request, validator.StatusRules()); err == nil {
			t.Fatalf("invalid expected version %d accepted", version)
		}
	}
	for _, version := range []int64{1, math.MaxInt64 - 1} {
		request := dto.StatusRequest{Params: get.Params, RequestBody: dto.StatusInput{ExpectedVersion: version, Status: status.Active}}
		if _, err := coreannotation.Process(request, validator.StatusRules()); err != nil {
			t.Fatalf("valid expected version %d rejected: %v", version, err)
		}
	}
}
