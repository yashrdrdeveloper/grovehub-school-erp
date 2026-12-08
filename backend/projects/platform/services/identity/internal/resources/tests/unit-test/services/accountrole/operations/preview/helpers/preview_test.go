package helpers_test

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	repohelpers "grovehub/services/identity/internal/app/repository/accountrole/helpers"
	accountrolehelpers "grovehub/services/identity/internal/app/services/accountrole/helpers"
	"grovehub/services/identity/internal/app/services/authorization"
)

func TestAssignmentPreview(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Account Role Assignment Preview Suite")
}

var _ = Describe("RoleIDs", func() {
	It("deduplicates and sorts old and new roles", func() {
		current := repo.Assignment{PrimaryRoleID: "b", SecondaryRoleIDs: []string{"c"}}
		request := accountrolehelpers.ToRepositoryReplacement(dto.Replace{PrimaryRoleID: "a", SecondaryRoleIDs: []string{"b"}})
		Expect(repohelpers.RoleIDs(current, request)).To(Equal([]string{"a", "b", "c"}))
	})
})

var _ = Describe("Evaluate", func() {
	var current repo.Assignment
	var request dto.Replace
	var candidates []repo.Candidate
	var effective []authconstants.PermissionCode

	BeforeEach(func() {
		current = repo.Assignment{AccountID: "account", Status: domainconstants.Active, Version: 2, PrimaryRoleID: "old"}
		request = dto.Replace{Version: 2, PrimaryRoleID: "new", SecondaryRoleIDs: []string{}}
		candidates = []repo.Candidate{
			{RoleID: "old", Status: domainconstants.RoleActive, Version: 1, Codes: []authconstants.PermissionCode{authconstants.AccountSearch}},
			{RoleID: "new", Status: domainconstants.RoleActive, Version: 3, Codes: []authconstants.PermissionCode{authconstants.AccountView}},
		}
		effective = []authconstants.PermissionCode{authconstants.AccountRoleAssign, authconstants.AccountSearch, authconstants.AccountView}
	})
	It("returns version-bound approval intent for eligible roles", func() {
		result, err := accountrolehelpers.Evaluate(current, request, candidates, effective)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.ApprovalRequired).To(BeTrue())
		Expect(result.RoleVersions).To(Equal([]dto.RoleVersion{{RoleID: "new", Version: 3}, {RoleID: "old", Version: 1}}))
	})
	It("rejects missing authority over current or proposed grants", func() {
		_, err := accountrolehelpers.Evaluate(current, request, candidates, effective[:2])
		Expect(err).To(MatchError(authorization.ErrForbidden))
		_, err = accountrolehelpers.Evaluate(current, request, candidates, []authconstants.PermissionCode{authconstants.AccountRoleAssign, authconstants.AccountView})
		Expect(err).To(MatchError(authorization.ErrForbidden))
	})
	It("rejects inactive targets, stale versions, and suspended accounts", func() {
		candidates[1].Status = domainconstants.RoleInactive
		_, err := accountrolehelpers.Evaluate(current, request, candidates, effective)
		Expect(err).To(MatchError(repo.ErrIneligible))
		request.Version = 1
		_, err = accountrolehelpers.Evaluate(current, request, candidates, effective)
		Expect(err).To(MatchError(repo.ErrVersionConflict))
		request.Version = 2
		current.Status = domainconstants.Suspended
		_, err = accountrolehelpers.Evaluate(current, request, candidates, effective)
		Expect(err).To(MatchError(repo.ErrIneligible))
	})
})
