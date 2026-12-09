package helpers_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fixture "grovehub/libs/core/annotation/internal/resources/tests/helpers"
	"grovehub/libs/core/annotation/internal/src/generators/mappers/helpers"
)

var _ = Describe("Discover", func() {
	It("supports explicit mappings to named embedded destination fields", func() {
		root := GinkgoT().TempDir()
		fixture.Write(root, "services/person/dto/output.go", `package dto
type Summary struct{}
type Output struct{ Summary; Name string }
`)
		fixture.Write(root, "services/person/mappers/mapper.go", `package mapper
import dto "example.org/demo/services/person/dto"
// @Mapper mapperImpl
type Mapper interface {
// @Mapping Summary=input.Summary
// @Mapping Name=input.Name
Map(input Source) dto.Output
}
type Source struct { Summary dto.Summary; Name string }
`)
		group, found, err := helpers.Discover(root, "example.org/demo", filepath.Join(root, "services", "person", "mappers"))
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(helpers.HasMethods(group)).To(BeTrue())
		output := filepath.Join(root, "generated.go")
		Expect(helpers.Write(group, output)).To(Succeed())
		generated, readErr := os.ReadFile(output)
		Expect(readErr).NotTo(HaveOccurred())
		Expect(string(generated)).To(ContainSubstring("Summary: input.Summary,"))
		Expect(string(generated)).To(ContainSubstring("Name:    input.Name,"))
	})

	It("supports named qualified embedded fields and rejects pointer embeddings", func() {
		root := GinkgoT().TempDir()
		fixture.Write(root, "services/person/base/types.go", `package base
type Summary struct{}
`)
		fixture.Write(root, "services/person/dto/types.go", `package dto
import "example.org/demo/services/person/base"
type Output struct{ base.Summary }
`)
		fixture.Write(root, "services/person/mappers/mapper.go", `package mapper
import alias "example.org/demo/services/person/dto"
import base "example.org/demo/services/person/base"
// @Mapper mapperImpl
type Mapper interface {
// @Mapping Summary=input
Map(input base.Summary) alias.Output
}
`)
		_, found, err := helpers.Discover(root, "example.org/demo", filepath.Join(root, "services", "person", "mappers"))
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())

		fixture.Write(root, "services/person/dto/types.go", `package dto
import "example.org/demo/services/person/base"
type Output struct{ *base.Summary }
`)
		_, _, err = helpers.Discover(root, "example.org/demo", filepath.Join(root, "services", "person", "mappers"))
		Expect(err).To(MatchError(ContainSubstring("unsupported embedded destination field")))
	})
})
