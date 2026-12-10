package helpers_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	"grovehub/services/identity/internal/app/services/capability/helpers"
	repo "grovehub/services/identity/internal/app/services/capability/readmodel"
)

func TestCapabilityHelpers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Capability Helpers Suite")
}

var _ = Describe("Actions", func() {
	It("does not advertise blocked or absent routes even for an actor holding their permissions", func() {
		actions := helpers.Actions([]authconstants.PermissionCode{authconstants.AccountCreate, authconstants.RoleCreate, authconstants.RolePermissionManage})
		Expect(actions["accountCreate"]).To(BeFalse())
		Expect(actions["roleCreate"]).To(BeTrue())
		Expect(actions["roleUpdate"]).To(BeFalse())
		Expect(actions["rolePermissionsSubmit"]).To(BeTrue())
		Expect(actions["permissionCatalog"]).To(BeFalse())
	})
})

var _ = Describe("Catalog", func() {
	It("excludes reserved, unknown and wrongly bound permissions and only marks held grants delegable", func() {
		rows := []repo.Entry{
			{Code: authconstants.RoleView, Feature: authconstants.RoleManagement},
			{Code: authconstants.RoleCreate, Feature: authconstants.RoleManagement},
			{Code: authconstants.RoleUpdate, Feature: authconstants.AccountManagement},
			{Code: authconstants.FeatureManage},
			{Code: "UNKNOWN"},
		}
		result := helpers.Catalog(rows, []authconstants.PermissionCode{authconstants.RoleView, authconstants.RolePermissionManage})
		Expect(result.Permissions).To(HaveLen(2))
		Expect(result.Permissions[0].CanDelegate).To(BeTrue())
		Expect(result.Permissions[1].CanDelegate).To(BeFalse())
		Expect(helpers.Catalog(rows, []authconstants.PermissionCode{authconstants.RoleView}).Permissions[0].CanDelegate).To(BeFalse())
	})
})
