package helpers_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coreannotation "grovehub/libs/core/annotation"
	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	accountdto "grovehub/services/identity/internal/app/dto/accountrole"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/entity"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	validatorimpl "grovehub/services/identity/internal/app/validators/approval/impl"
)

var _ = Describe("Permission rules", func() {
	It("sorts codes and rejects invalid sets", func() {
		request := dto.CreatePermissions{Intent: dto.PermissionIntent{RoleID: target, Version: 1, Codes: []authconstants.PermissionCode{authconstants.RoleView, authconstants.RoleCreate}}, Reason: "Reason", IdempotencyKey: "key"}
		validator := validatorimpl.New()
		normalized, err := coreannotation.Process(request, validator.PermissionRules())
		Expect(err).NotTo(HaveOccurred())
		Expect(normalized.Intent.Codes).To(Equal([]authconstants.PermissionCode{authconstants.RoleCreate, authconstants.RoleView}))
		request.Intent.Codes = []authconstants.PermissionCode{}
		normalized, err = coreannotation.Process(request, validator.PermissionRules())
		Expect(err).NotTo(HaveOccurred())
		Expect(normalized.Intent.Codes).NotTo(BeNil())
		request.Intent.Codes = nil
		_, err = coreannotation.Process(request, validator.PermissionRules())
		Expect(err).To(MatchError(repo.ErrInvalid))
		request.Intent.Codes = []authconstants.PermissionCode{authconstants.RoleView, authconstants.RoleView}
		_, err = coreannotation.Process(request, validator.PermissionRules())
		Expect(err).To(MatchError(repo.ErrInvalid))
		request.Intent.Codes = []authconstants.PermissionCode{authconstants.FeatureManage}
		_, err = coreannotation.Process(request, validator.PermissionRules())
		Expect(err).To(MatchError(repo.ErrInvalid))
	})
})

var _ = Describe("Assignment rules", func() {
	It("requires a version stamp for each proposed role and sorts role versions", func() {
		other := "22222222-2222-4222-8222-222222222222"
		request := dto.CreateAssignment{Intent: dto.AssignmentIntent{AccountID: target, Version: 2, PrimaryRoleID: other, SecondaryRoleIDs: []string{target}, RoleVersions: []accountdto.RoleVersion{{RoleID: other, Version: 2}, {RoleID: target, Version: 1}}}, Reason: "Reason", IdempotencyKey: "key"}
		normalized, err := coreannotation.Process(request, validatorimpl.New().AssignmentRules())
		Expect(err).NotTo(HaveOccurred())
		Expect(normalized.Intent.RoleVersions[0].RoleID).To(Equal(target))
		request.Intent.RoleVersions = request.Intent.RoleVersions[:1]
		_, err = coreannotation.Process(request, validatorimpl.New().AssignmentRules())
		Expect(err).To(MatchError(repo.ErrInvalid))
	})
})

var _ = Describe("NormalizeIntent", func() {
	It("accepts JSONB key reordering but rejects changed versions and unknown fields", func() {
		intent := dto.PermissionIntent{RoleID: target, Version: 1, Codes: []authconstants.PermissionCode{authconstants.RoleView}}
		_, digest, err := helpers.EncodeIntent(intent)
		Expect(err).NotTo(HaveOccurred())
		request := entity.ApprovalRequest{RequestType: kind.RolePermissionChange, PayloadSHA256: digest, Reason: "Reason", IdempotencyKey: "key", Payload: json.RawMessage(`{"version":1,"permissionCodes":["IDENTITY_ROLE_VIEW"],"roleId":"11111111-1111-4111-8111-111111111111"}`)}
		normalized, err := helpers.NormalizeIntent(request)
		Expect(err).NotTo(HaveOccurred())
		Expect(normalized.Payload).To(MatchJSON(request.Payload))
		request.Payload = json.RawMessage(`{"version":2,"permissionCodes":["IDENTITY_ROLE_VIEW"],"roleId":"11111111-1111-4111-8111-111111111111"}`)
		_, err = helpers.NormalizeIntent(request)
		Expect(err).To(MatchError(repo.ErrConflict))
		request.Payload = json.RawMessage(`{"version":1,"permissionCodes":["IDENTITY_ROLE_VIEW"],"roleId":"11111111-1111-4111-8111-111111111111","extra":true}`)
		_, err = helpers.NormalizeIntent(request)
		Expect(err).To(MatchError(repo.ErrInvalid))
	})
})
