package projectcatalog_test

import (
	"errors"
	"testing"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/services/identity/client/projectcatalog"
	validator "grovehub/services/identity/internal/app/validators/projectcatalog"
	validatorimpl "grovehub/services/identity/internal/app/validators/projectcatalog/impl"
)

const projectID = "0199c0fa-aaaa-7aaa-8aaa-aaaaaaaaaaaa"

func TestProjectCatalogRules(t *testing.T) {
	validation := validatorimpl.NewProjectCatalogValidator()
	t.Run("batch qualifies and sorts definitions", func(t *testing.T) {
		input := validator.BatchInput{ProjectID: projectID, Request: projectcatalog.Request{
			Features:    []projectcatalog.Feature{{Code: "ZETA", Module: "MODULE", Name: "Zeta"}, {Code: "ALPHA", Module: "MODULE", Name: "Alpha"}},
			Permissions: []projectcatalog.Permission{{Code: "VIEW", Module: "MODULE", Name: "View", FeatureCode: "ALPHA"}},
		}}
		got, err := coreannotation.Process(input, validation.BatchRules())
		if err != nil {
			t.Fatal(err)
		}
		if got.Request.Features[0].Code >= got.Request.Features[1].Code || got.Request.Features[0].Code != "PROJECT_0199C0FAAAAA7AAA8AAAAAAAAAAAAAAA_ALPHA" {
			t.Fatalf("unexpected feature order or qualification: %#v", got.Request.Features)
		}
		if got.Request.Permissions[0].FeatureCode != got.Request.Features[0].Code {
			t.Fatalf("permission feature binding was not qualified: %#v", got.Request.Permissions[0])
		}
	})
	t.Run("batch rejects duplicate identifiers", func(t *testing.T) {
		_, err := coreannotation.Process(validator.BatchInput{ProjectID: projectID, Request: projectcatalog.Request{
			Features: []projectcatalog.Feature{{Code: "DUP", Module: "MODULE", Name: "One"}, {Code: "DUP", Module: "MODULE", Name: "Two"}},
		}}, validation.BatchRules())
		if !errors.Is(err, projectcatalog.ErrInvalid) {
			t.Fatalf("expected ErrInvalid, got %v", err)
		}
	})
	t.Run("activation qualifies both sets", func(t *testing.T) {
		got, err := coreannotation.Process(validator.ActivationInput{ProjectID: projectID, Request: projectcatalog.ActivationRequest{
			Features: []string{"FEATURE"}, Permissions: []string{"PERMISSION"},
		}}, validation.ActivationRules())
		if err != nil {
			t.Fatal(err)
		}
		if got.Request.Features[0] != "PROJECT_0199C0FAAAAA7AAA8AAAAAAAAAAAAAAA_FEATURE" || got.Request.Permissions[0] != "PROJECT_0199C0FAAAAA7AAA8AAAAAAAAAAAAAAA_PERMISSION" {
			t.Fatalf("unexpected activation input: %#v", got.Request)
		}
	})
	t.Run("entitlement and provision validate before returning qualified inputs", func(t *testing.T) {
		enabled := true
		entitlement, err := coreannotation.Process(validator.EntitlementInput{ProjectID: projectID, Request: projectcatalog.EntitlementRequest{
			TenantID: projectID, FeatureCode: "FEATURE", Enabled: &enabled,
		}}, validation.EntitlementRules())
		if err != nil || entitlement.Request.FeatureCode != "PROJECT_0199C0FAAAAA7AAA8AAAAAAAAAAAAAAA_FEATURE" {
			t.Fatalf("unexpected entitlement result: %#v, %v", entitlement, err)
		}
		provision, err := coreannotation.Process(validator.ProvisionInput{ProjectID: projectID, Request: projectcatalog.ProvisionRequest{
			TenantID: projectID, AccountID: "0199c0fa-bbbb-7bbb-8bbb-bbbbbbbbbbbb", AccountVersion: 1, Permissions: []string{"VIEW"},
		}}, validation.ProvisionRules())
		if err != nil || provision.Request.Permissions[0] != "PROJECT_0199C0FAAAAA7AAA8AAAAAAAAAAAAAAA_VIEW" {
			t.Fatalf("unexpected provision result: %#v, %v", provision, err)
		}
	})
}
