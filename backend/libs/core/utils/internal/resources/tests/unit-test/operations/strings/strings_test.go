package strings_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"grovehub/libs/core/utils"
	"grovehub/libs/core/utils/internal/src/operations/strings"
)

var _ = Describe("OptionalString", func() {
	It("maps only the empty string to nil", func() {
		Expect(strings.OptionalString("")).To(BeNil())
		for _, value := range []string{"value", "  value  ", " ", "é"} {
			got := strings.OptionalString(value)
			Expect(got).NotTo(BeNil())
			Expect(*got).To(Equal(value))
		}
	})

	It("returns independent pointers without shared state", func() {
		first := strings.OptionalString("value")
		second := strings.OptionalString("value")
		*first = "changed"
		Expect(*second).To(Equal("value"))
	})
})

var _ = Describe("NullableString", func() {
	It("maps nil to empty and preserves all nonnil values", func() {
		Expect(strings.NullableString(nil)).To(BeEmpty())
		for _, value := range []string{"", "value", "  value  ", " ", "é"} {
			Expect(strings.NullableString(&value)).To(Equal(value))
		}
	})
})

var _ = Describe("GetEnvStringOrDefault", func() {
	It("returns the environment value or fallback when empty", func() {
		key := "GROVEHUB_CORE_UTILS_TEST_ENV"
		GinkgoT().Setenv(key, "  value  ")
		Expect(utils.GetEnvString(key)).To(Equal("  value  "))
		GinkgoT().Setenv(key, "")
		Expect(utils.GetEnvStringOrDefault(key, "fallback")).To(Equal("fallback"))
	})
})
