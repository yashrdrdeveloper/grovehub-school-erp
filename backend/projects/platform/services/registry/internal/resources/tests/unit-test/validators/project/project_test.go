package project_test

import (
	"math"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/project"
	validatorimpl "grovehub/services/registry/internal/app/validators/project/impl"
)

func TestProjectRules(t *testing.T) {
	validator := validatorimpl.NewProjectValidator()
	create := dto.CreateRequest{RequestBody: dto.CreateInput{Code: "abc_1", Name: "Canonical name"}}
	if _, err := coreannotation.Process(create, validator.CreateRules()); err != nil {
		t.Fatalf("canonical project input rejected: %v", err)
	}
	create.RequestBody.Name = " padded "
	if _, err := coreannotation.Process(create, validator.CreateRules()); err == nil {
		t.Fatal("noncanonical project name accepted")
	}
	get := dto.GetRequest{Params: dto.Params{ProjectID: "10000000-0000-4000-8000-000000000001"}}
	if _, err := coreannotation.Process(get, validator.GetRules()); err != nil {
		t.Fatalf("canonical project ID rejected: %v", err)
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
