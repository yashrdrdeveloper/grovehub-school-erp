package helpers_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coreannotation "grovehub/libs/core/annotation"
	kind "grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	servicehelpers "grovehub/services/identity/internal/app/services/approval/helpers"
	validatorimpl "grovehub/services/identity/internal/app/validators/approval/impl"
)

func TestApprovalHelpers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Approval Helpers Suite")
}

const target = "11111111-1111-4111-8111-111111111111"

var _ = Describe("Lifecycle rules", func() {
	It("normalizes the typed payload and produces a stable digest", func() {
		request := dto.CreateLifecycle{Type: kind.AccountLifecycleChange, Intent: dto.LifecycleIntent{TargetID: target, Version: 1, Action: "SUSPEND"}, Reason: " Review ", IdempotencyKey: "key"}
		validator := validatorimpl.New()
		normalized, err := coreannotation.Process(request, validator.LifecycleRules())
		Expect(err).NotTo(HaveOccurred())
		code, payload, digest, err := servicehelpers.BuildLifecycle(normalized)
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(authconstants.AccountSuspend))
		Expect(normalized.Reason).To(Equal("Review"))
		Expect(normalized.Intent.Action).To(Equal("suspend"))
		Expect(payload).To(MatchJSON(`{"targetId":"11111111-1111-4111-8111-111111111111","version":1,"action":"suspend"}`))
		again, err := coreannotation.Process(normalized, validator.LifecycleRules())
		Expect(err).NotTo(HaveOccurred())
		_, _, repeated, err := servicehelpers.BuildLifecycle(again)
		Expect(err).NotTo(HaveOccurred())
		Expect(repeated).To(Equal(digest))
		request.Intent.Version++
		changedRequest, err := coreannotation.Process(request, validator.LifecycleRules())
		Expect(err).NotTo(HaveOccurred())
		_, _, changed, err := servicehelpers.BuildLifecycle(changedRequest)
		Expect(err).NotTo(HaveOccurred())
		Expect(changed).NotTo(Equal(digest))
	})
	It("rejects unknown owner request types and invalid actions", func() {
		request := dto.CreateLifecycle{Type: kind.PermissionAccess, Intent: dto.LifecycleIntent{TargetID: target, Version: 1, Action: "ACTIVATE"}, Reason: "Review", IdempotencyKey: "key"}
		_, err := coreannotation.Process(request, validatorimpl.New().LifecycleRules())
		Expect(err).To(MatchError(repo.ErrInvalid))
		request.Type = kind.RoleLifecycleChange
		request.Intent.Action = "DELETE"
		_, err = coreannotation.Process(request, validatorimpl.New().LifecycleRules())
		Expect(err).To(MatchError(repo.ErrInvalid))
	})
})

var _ = Describe("ValidatePolicy", func() {
	It("requires contiguous school-delegable steps", func() {
		policy := repo.Policy{PolicyID: target, Steps: []repo.Step{{Number: 1, Permission: authconstants.RoleDeactivate}}}
		Expect(servicehelpers.ValidatePolicy(policy)).To(Succeed())
		policy.Steps[0].Number = 2
		Expect(servicehelpers.ValidatePolicy(policy)).To(MatchError(repo.ErrPolicy))
		policy.Steps[0].Number = 1
		policy.Steps[0].Permission = authconstants.FeatureManage
		Expect(servicehelpers.ValidatePolicy(policy)).To(MatchError(repo.ErrPolicy))
	})
})
