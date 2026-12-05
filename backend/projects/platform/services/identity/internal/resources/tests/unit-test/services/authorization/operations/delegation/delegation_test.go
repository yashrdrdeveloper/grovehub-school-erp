package delegation_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/delegation"
)

func TestDelegation(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Delegation Suite")
}

var _ = Describe("Preview", func() {
	It("returns deterministic changes without mutating inputs", func() {
		held := []authconstants.PermissionCode{authconstants.RolePermissionManage, authconstants.AccountView, authconstants.AccountSearch, authconstants.AccountUpdate}
		current := []authconstants.PermissionCode{authconstants.AccountUpdate}
		requested := []authconstants.PermissionCode{authconstants.AccountView, authconstants.AccountSearch}
		change, err := delegation.Preview(held, current, requested)
		Expect(err).NotTo(HaveOccurred())
		Expect(change.Added).To(Equal([]authconstants.PermissionCode{authconstants.AccountSearch, authconstants.AccountView}))
		Expect(change.Removed).To(Equal(current))
		Expect(requested[0]).To(Equal(authconstants.AccountView))
	})
	It("denies missing manager capability, unheld grants, unheld removals and restricted permissions", func() {
		_, err := delegation.Preview(nil, nil, nil)
		Expect(err).To(MatchError(authorization.ErrForbidden))
		held := []authconstants.PermissionCode{authconstants.RolePermissionManage}
		_, err = delegation.Preview(held, nil, []authconstants.PermissionCode{authconstants.AccountView})
		Expect(err).To(MatchError(authorization.ErrForbidden))
		_, err = delegation.Preview(held, []authconstants.PermissionCode{authconstants.AccountView}, nil)
		Expect(err).To(MatchError(authorization.ErrForbidden))
		for _, code := range []authconstants.PermissionCode{authconstants.PermissionRegister, authconstants.FeatureRegister, authconstants.FeatureManage} {
			_, err = delegation.Preview(append(held, code), nil, []authconstants.PermissionCode{code})
			Expect(err).To(MatchError(delegation.ErrInvalidSet))
		}
	})
	It("rejects unknown or duplicate codes and supports empty replacement", func() {
		held := []authconstants.PermissionCode{authconstants.RolePermissionManage, authconstants.AccountView}
		_, err := delegation.Preview(held, nil, []authconstants.PermissionCode{"UNKNOWN"})
		Expect(err).To(MatchError(delegation.ErrInvalidSet))
		_, err = delegation.Preview(held, nil, []authconstants.PermissionCode{authconstants.AccountView, authconstants.AccountView})
		Expect(err).To(MatchError(delegation.ErrInvalidSet))
		change, err := delegation.Preview(held, []authconstants.PermissionCode{authconstants.AccountView}, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(change.Removed).To(Equal([]authconstants.PermissionCode{authconstants.AccountView}))
		change, err = delegation.Preview(held, nil, nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(change.Added).To(BeEmpty())
		Expect(change.Removed).To(BeEmpty())
	})
})
