package helpers_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	coreerrors "grovehub/libs/core/errors"
	validators "grovehub/services/foundation/internal/app/validators/person/helpers"
	ids "grovehub/services/foundation/internal/resources/tests/constants/person"
)

// @Testing suite=FoundationPersonValidation
func GIDSpecs() {
	Describe("NormalizeGID", func() {
		It("returns a valid UUIDv7 in canonical form", func() {
			value, err := validators.NormalizeGID(ids.GID)
			Expect(err).NotTo(HaveOccurred())
			Expect(value).To(Equal(ids.GID))
		})
		It("rejects an invalid identifier with a domain error", func() {
			_, err := validators.NormalizeGID("not-a-uuid")
			Expect(err).To(HaveOccurred())
			var typed *coreerrors.Error
			Expect(err).To(BeAssignableToTypeOf(typed))
		})
	})
}
