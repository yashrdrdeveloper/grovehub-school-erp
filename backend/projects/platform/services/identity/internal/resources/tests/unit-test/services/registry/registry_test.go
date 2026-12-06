package registry_test

import (
	"context"
	"errors"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	registrybootstrap "grovehub/services/identity/internal/app/bootstrap/registry"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	registryrepo "grovehub/services/identity/internal/app/repository/registry"
	"grovehub/services/identity/internal/app/services/registry"
	"grovehub/services/identity/internal/app/services/registry/helpers"
)

func TestRegistryService(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Registry Service Suite")
}

type recorder struct {
	calls int
	batch registryrepo.Batch
	err   error
}

func (repo *recorder) Register(ctx context.Context, batch registryrepo.Batch) (registryrepo.Result, error) {
	repo.calls++
	repo.batch = batch
	if repo.err != nil {
		return registryrepo.Result{}, repo.err
	}
	return registryrepo.Result{FeaturesCreated: len(batch.Features), PermissionsCreated: len(batch.Permissions)}, nil
}

var _ = Describe("PrepareBatch", func() {
	It("resolves canonical metadata and deterministic order without modifying input", func() {
		request := registry.Request{
			Features:    []authconstants.FeatureCode{authconstants.RoleManagement, authconstants.AccountManagement},
			Permissions: []authconstants.PermissionCode{authconstants.RoleView, authconstants.AccountSearch, authconstants.AccountSelfView},
		}
		batch, err := helpers.PrepareBatch(request)
		Expect(err).NotTo(HaveOccurred())
		Expect(batch.Features[0].Code).To(Equal(authconstants.AccountManagement))
		Expect(batch.Permissions[0].Code).To(Equal(authconstants.AccountSearch))
		Expect(batch.Permissions[0].Feature).To(Equal(authconstants.AccountManagement))
		Expect(batch.Permissions[1].Feature).To(BeEmpty())
		Expect(batch.Permissions[1].Name).To(Equal("View own account"))
		Expect(request.Features[0]).To(Equal(authconstants.RoleManagement))
		Expect(request.Permissions[0]).To(Equal(authconstants.RoleView))
	})

	It("rejects empty, oversized, unknown and duplicate input", func() {
		cases := []registry.Request{
			{},
			{Features: make([]authconstants.FeatureCode, 101)},
			{Features: []authconstants.FeatureCode{"UNKNOWN"}},
			{Permissions: []authconstants.PermissionCode{"UNKNOWN"}},
			{Features: []authconstants.FeatureCode{authconstants.RoleManagement, authconstants.RoleManagement}},
			{Permissions: []authconstants.PermissionCode{authconstants.AccountSearch, authconstants.AccountSearch}},
		}
		for _, request := range cases {
			batch, err := helpers.PrepareBatch(request)
			Expect(err).To(MatchError(registry.ErrInvalidBatch))
			Expect(batch).To(Equal(registryrepo.Batch{}))
		}
	})

	It("keeps every known permission binding within the code-owned feature vocabulary", func() {
		seen := make(map[authconstants.PermissionCode]bool)
		for _, definition := range authhelpers.PermissionCatalog() {
			Expect(seen[definition.Code]).To(BeFalse())
			seen[definition.Code] = true
			Expect(definition.Name).NotTo(BeEmpty())
			if definition.Feature != "" {
				Expect(authhelpers.IsKnownFeature(definition.Feature)).To(BeTrue())
			}
		}
		Expect(seen).To(HaveLen(22))
	})

	It("accepts service-owned definitions only in their module namespace", func() {
		request := registry.Request{
			Module: "AUDIT",
			FeatureDefinitions: []authconstants.FeatureDefinition{{
				Module: "AUDIT", Code: "AUDIT_ACTIVITY_MANAGEMENT", Name: "Audit activity",
			}},
			PermissionDefinitions: []authconstants.PermissionDefinition{{
				Module: "AUDIT", Code: "AUDIT_ACTIVITY_VIEW", Name: "View tenant audit activity",
				Feature: "AUDIT_ACTIVITY_MANAGEMENT", Delegation: authconstants.TenantDelegable,
			}},
		}
		batch, err := helpers.PrepareBatch(request)
		Expect(err).NotTo(HaveOccurred())
		Expect(batch.Features).To(HaveLen(1))
		Expect(batch.Permissions).To(HaveLen(1))
		Expect(batch.Permissions[0].Module).To(Equal("AUDIT"))
		Expect(batch.Permissions[0].Feature).To(Equal(authconstants.FeatureCode("AUDIT_ACTIVITY_MANAGEMENT")))

		request.PermissionDefinitions[0].Code = "IDENTITY_AUDIT_VIEW"
		_, err = helpers.PrepareBatch(request)
		Expect(err).To(MatchError(registry.ErrInvalidBatch))
		request.Module = "IDENTITY"
		_, err = helpers.PrepareBatch(request)
		Expect(err).To(MatchError(registry.ErrInvalidBatch))
	})
})

var _ = Describe("Register", func() {
	It("rejects invalid input before persistence and forwards only canonical definitions", func() {
		repo := &recorder{}
		service := registrybootstrap.New(repo)
		_, err := service.Register(context.Background(), registry.Request{Permissions: []authconstants.PermissionCode{"UNKNOWN"}})
		Expect(err).To(MatchError(registry.ErrInvalidBatch))
		Expect(repo.calls).To(BeZero())
		result, err := service.Register(context.Background(), registry.Request{Features: []authconstants.FeatureCode{authconstants.RoleManagement}, Permissions: []authconstants.PermissionCode{authconstants.RoleView}})
		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal(registryrepo.Result{FeaturesCreated: 1, PermissionsCreated: 1}))
		Expect(repo.calls).To(Equal(1))
		Expect(repo.batch.Permissions[0].Feature).To(Equal(authconstants.RoleManagement))
		repo.err = errors.New("transaction failed")
		result, err = service.Register(context.Background(), registry.Request{Permissions: []authconstants.PermissionCode{authconstants.RoleView}})
		Expect(err).To(MatchError(repo.err))
		Expect(result).To(Equal(registryrepo.Result{}))
	})
})
