package role_test

import (
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	coreannotation "grovehub/libs/core/annotation"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	apperrors "grovehub/services/identity/internal/app/constants/error"
	roledto "grovehub/services/identity/internal/app/dto/role"
	rolevalidator "grovehub/services/identity/internal/app/validators/role/impl"
)

func TestRoleValidator(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Role Validator Suite")
}

var _ = Describe("NormalizeCreateDraft", func() {
	It("normalizes whitespace while preserving input", func() {
		input := roledto.CreateDraft{Name: " Teacher ", Description: " Example ", Personas: []authconstants.PersonaCode{"TEACHER"}}
		actual, err := coreannotation.Process(input, rolevalidator.NewRoleValidator().CreateDraftRules())
		Expect(err).NotTo(HaveOccurred())
		Expect(actual.Name).To(Equal("Teacher"))
		Expect(actual.Description).To(Equal("Example"))
		Expect(input.Name).To(Equal(" Teacher "))
	})
	It("rejects invalid names, descriptions and personas", func() {
		for _, input := range []roledto.CreateDraft{
			{},
			{Name: "Teacher"},
			{Name: strings.Repeat("a", 121), Personas: []authconstants.PersonaCode{"TEACHER"}},
			{Name: "Teacher", Description: strings.Repeat("a", 1001), Personas: []authconstants.PersonaCode{"TEACHER"}},
			{Name: "Teacher", Personas: []authconstants.PersonaCode{"invalid-persona"}},
			{Name: "Teacher", Personas: []authconstants.PersonaCode{"TEACHER", "TEACHER"}},
			{Name: "Teacher", Description: "\x00", Personas: []authconstants.PersonaCode{"TEACHER"}},
			{Name: string([]byte{0xff}), Personas: []authconstants.PersonaCode{"TEACHER"}},
		} {
			_, err := coreannotation.Process(input, rolevalidator.NewRoleValidator().CreateDraftRules())
			Expect(err).To(MatchError(apperrors.ErrInvalidRoleDraft))
		}
	})
})

var _ = Describe("NormalizeID", func() {
	It("normalizes valid UUIDs and rejects malformed or nil UUIDs", func() {
		actual, err := rolevalidator.NewRoleValidator().NormalizeID("AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA")
		Expect(err).NotTo(HaveOccurred())
		Expect(actual).To(Equal("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"))
		for _, value := range []string{"", "bad", "00000000-0000-0000-0000-000000000000"} {
			_, err := rolevalidator.NewRoleValidator().NormalizeID(value)
			Expect(err).To(MatchError(apperrors.ErrInvalidRoleID))
		}
	})
})

var _ = Describe("NormalizeUpdateMetadata", func() {
	It("normalizes complete metadata and preserves the expected version", func() {
		result, err := coreannotation.Process(roledto.UpdateMetadata{Name: " Teacher ", Personas: []authconstants.PersonaCode{"TEACHER"}, Version: 2}, rolevalidator.NewRoleValidator().UpdateMetadataRules())
		Expect(err).NotTo(HaveOccurred())
		Expect(result.Name).To(Equal("Teacher"))
		Expect(result.Version).To(Equal(int64(2)))
	})
	It("rejects nonpositive versions and invalid metadata", func() {
		_, err := coreannotation.Process(roledto.UpdateMetadata{}, rolevalidator.NewRoleValidator().UpdateMetadataRules())
		Expect(err).To(MatchError(apperrors.ErrInvalidRoleVersion))
		_, err = coreannotation.Process(roledto.UpdateMetadata{Version: 1}, rolevalidator.NewRoleValidator().UpdateMetadataRules())
		Expect(err).To(MatchError(apperrors.ErrInvalidRoleDraft))
	})
})
