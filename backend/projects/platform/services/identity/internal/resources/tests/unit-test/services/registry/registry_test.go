package registry_test

import (
	"context"
	"errors"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	registrybootstrap "grovehub/services/identity/internal/app/bootstrap/impl/services/registry"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/feature"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/registry"
	"grovehub/services/identity/internal/app/services/registry/helpers"
)

func TestRegistryService(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Registry Service Suite")
}

type featureStore struct {
	values map[string]entity.Feature
	calls  int
	err    error
}

func (store *featureStore) Create(_ context.Context, value entity.Feature) (bool, error) {
	store.calls++
	if store.err != nil {
		return false, store.err
	}
	if _, ok := store.values[value.Code]; ok {
		return false, nil
	}
	store.values[value.Code] = value
	return true, nil
}
func (store *featureStore) ActivateByCode(context.Context, string) error { return nil }
func (store *featureStore) GetByCode(_ context.Context, code string) (entity.Feature, error) {
	value, ok := store.values[code]
	if !ok {
		return entity.Feature{}, feature.ErrNotFound
	}
	return value, nil
}

var _ feature.Repository = (*featureStore)(nil)

type permissionStore struct {
	values map[string]entity.Permission
	calls  int
	err    error
}

func (store *permissionStore) Create(_ context.Context, value entity.Permission) (bool, error) {
	store.calls++
	if store.err != nil {
		return false, store.err
	}
	if _, ok := store.values[value.Code]; ok {
		return false, nil
	}
	store.values[value.Code] = value
	return true, nil
}
func (store *permissionStore) ActivateByCode(context.Context, string) error { return nil }
func (store *permissionStore) GetByCode(_ context.Context, code string) (entity.Permission, error) {
	value, ok := store.values[code]
	if !ok {
		return entity.Permission{}, permission.ErrNotFound
	}
	return value, nil
}

var _ permission.Repository = (*permissionStore)(nil)

type guard struct{ err error }

func (value *guard) Run(ctx context.Context, operation func(context.Context) error) error {
	if value.err != nil {
		return value.err
	}
	return operation(ctx)
}

var _ authority.GlobalGuard = (*guard)(nil)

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
			Expect(batch).To(Equal(registry.Batch{}))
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
		features := &featureStore{values: map[string]entity.Feature{}}
		permissions := &permissionStore{values: map[string]entity.Permission{}}
		lock := &guard{}
		service := registrybootstrap.New(features, permissions, lock)
		_, err := service.Register(context.Background(), registry.Request{Permissions: []authconstants.PermissionCode{"UNKNOWN"}})
		Expect(err).To(MatchError(registry.ErrInvalidBatch))
		Expect(features.calls + permissions.calls).To(BeZero())
		result, err := service.Register(context.Background(), registry.Request{Features: []authconstants.FeatureCode{authconstants.RoleManagement}, Permissions: []authconstants.PermissionCode{authconstants.RoleView}})
		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal(registry.Result{FeaturesCreated: 1, PermissionsCreated: 1}))
		Expect(features.values[string(authconstants.RoleManagement)].Code).To(Equal(string(authconstants.RoleManagement)))
		lock.err = errors.New("transaction failed")
		result, err = service.Register(context.Background(), registry.Request{Permissions: []authconstants.PermissionCode{authconstants.RoleView}})
		Expect(err).To(MatchError(lock.err))
		Expect(result).To(Equal(registry.Result{}))
	})
})
