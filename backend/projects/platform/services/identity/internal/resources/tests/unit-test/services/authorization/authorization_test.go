package authorization_test

import (
	"context"
	"errors"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	schoolgateway "grovehub/libs/platform/session"
	authorizationimpl "grovehub/services/identity/internal/app/bootstrap/impl/services/authorization"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	"grovehub/services/identity/internal/app/services/authorization"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
	"grovehub/services/identity/internal/app/services/security/principal"
)

func TestAuthorizationService(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Authorization Service Suite")
}

type loader struct {
	snapshot authorizationrepo.Snapshot
	err      error
	calls    int
	tenant   string
	account  string
}

func (repository *loader) LoadSnapshot(ctx context.Context, tenantID string, accountID string) (authorizationrepo.Snapshot, error) {
	repository.calls++
	repository.tenant = tenantID
	repository.account = accountID
	return repository.snapshot, repository.err
}

var _ = Describe("Authorization service", func() {
	var repo *loader
	var service authorization.Service
	var ctx context.Context

	BeforeEach(func() {
		repo = &loader{snapshot: authorizationrepo.Snapshot{
			AccountID: "actor", TenantID: "school", Status: domainconstants.Active,
			Roles: []authorizationrepo.RoleGrant{
				{RoleID: "role", TenantID: "school", Active: true, Permissions: []authconstants.PermissionCode{authconstants.AccountSearch, authconstants.AccountSelfView}},
				{RoleID: "second", TenantID: "school", Active: true, Permissions: []authconstants.PermissionCode{authconstants.AccountSelfView}},
			},
			Permissions: map[authconstants.PermissionCode]authorizationrepo.PermissionState{
				authconstants.AccountSearch:   {Active: true, Feature: authconstants.AccountManagement},
				authconstants.AccountSelfView: {Active: true},
			},
			Features: map[authconstants.FeatureCode]authorizationrepo.FeatureState{authconstants.AccountManagement: {Active: true, Enabled: true}},
		}}
		ctx = schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", TenantID: "school", SessionID: "session", Admin: true})
		service = authorizationimpl.New(repo)
	})

	It("uses only the verified actor scope and rechecks authority on every call", func() {
		Expect(service.Require(ctx, authconstants.AccountSearch)).To(Succeed())
		Expect(repo.tenant).To(Equal("school"))
		Expect(repo.account).To(Equal("actor"))
		repo.snapshot.Features[authconstants.AccountManagement] = authorizationrepo.FeatureState{Active: true}
		Expect(service.Require(ctx, authconstants.AccountSearch)).To(MatchError(authorization.ErrForbidden))
		Expect(repo.calls).To(Equal(2))
	})

	It("lists effective permissions once with no duplicates or implicit admin access", func() {
		actual, err := service.Effective(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(actual).To(Equal([]authconstants.PermissionCode{authconstants.AccountSearch, authconstants.AccountSelfView}))
		Expect(repo.calls).To(Equal(1))
		Expect(service.Require(ctx, authconstants.AccountDeactivate)).To(MatchError(authorization.ErrForbidden))
	})

	It("rejects unauthenticated, tenantless and unknown permission requests before I/O", func() {
		Expect(service.Require(context.Background(), authconstants.AccountSearch)).To(MatchError(principal.ErrAuthenticationRequired))
		tenantless := schoolgateway.WithPrincipal(context.Background(), schoolgateway.Principal{AccountID: "actor", SessionID: "session"})
		Expect(service.Require(tenantless, authconstants.AccountSearch)).To(MatchError(principal.ErrTenantForbidden))
		Expect(service.Require(ctx, authconstants.PermissionCode("UNREGISTERED"))).To(MatchError(authorization.ErrForbidden))
		Expect(repo.calls).To(BeZero())
	})

	It("fails closed for missing, inactive or out-of-scope accounts", func() {
		repo.err = authorizationrepo.ErrNotFound
		Expect(service.Require(ctx, authconstants.AccountSearch)).To(MatchError(authorization.ErrForbidden))
		repo.err = nil
		repo.snapshot.Status = domainconstants.Suspended
		Expect(service.Require(ctx, authconstants.AccountSearch)).To(MatchError(authorization.ErrForbidden))
		repo.snapshot.Status = domainconstants.Active
		repo.snapshot.TenantID = "foreign"
		Expect(service.Require(ctx, authconstants.AccountSearch)).To(MatchError(authorization.ErrForbidden))
		repo.snapshot.TenantID = "school"
		repo.snapshot.AccountID = "foreign"
		actual, err := service.Effective(ctx)
		Expect(err).To(MatchError(authorization.ErrForbidden))
		Expect(actual).To(BeNil())
	})

	It("does not return grants on a repository failure", func() {
		repo.err = errors.New("database unavailable")
		err := service.Require(ctx, authconstants.AccountSearch)
		Expect(errors.Is(err, authorization.ErrUnavailable)).To(BeTrue())
		Expect(errors.Is(err, repo.err)).To(BeTrue())
		actual, err := service.Effective(ctx)
		Expect(errors.Is(err, authorization.ErrUnavailable)).To(BeTrue())
		Expect(actual).To(BeNil())
		Expect(authorizationimpl.New(nil).Require(ctx, authconstants.AccountSearch)).To(MatchError(authorization.ErrUnavailable))
	})
})
