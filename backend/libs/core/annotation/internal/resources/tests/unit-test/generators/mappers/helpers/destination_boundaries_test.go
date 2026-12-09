package helpers_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fixture "grovehub/libs/core/annotation/internal/resources/tests/helpers"
	"grovehub/libs/core/annotation/internal/src/generators/mappers/helpers"
)

var _ = Describe("Mapper destination ownership", func() {
	It("allows same-service destinations and rejects adjacent service names", func() {
		source := "// @Mapper impl\ntype Mapper interface{\n// @Mapping Name=input\nMap(input string) dto.Record }"
		root, dir := mapperEdgeFixture(source, "type Record struct{Name string}")
		_, found, err := helpers.Discover(root, "example.com/project", dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())

		path := filepath.Join(dir, "record.go")
		content := fixture.Read(path)
		content = strings.Replace(content, "/services/demo/dto", "/services/demo-other/dto", 1)
		Expect(os.WriteFile(path, []byte(content), 0644)).To(Succeed())
		fixture.Write(root, "services/demo-other/dto/record.go", "package dto\ntype Record struct{Name string}")
		_, _, err = helpers.Discover(root, "example.com/project", dir)
		Expect(err).To(MatchError(ContainSubstring(`not owned by mapper service "demo"`)))
	})

	It("rejects an imported DTO path that is invalid or not a directory", func() {
		source := "// @Mapper impl\ntype Mapper interface{\n// @Mapping Name=input\nMap(input string) dto.Record }"
		root, dir := mapperEdgeFixture(source, "type Record struct{Name string}")
		path := filepath.Join(dir, "record.go")
		content := fixture.Read(path)
		Expect(os.WriteFile(path, []byte(strings.Replace(content, "/services/demo/dto", "/services/demo/dto?invalid", 1)), 0644)).To(Succeed())
		_, _, err := helpers.Discover(root, "example.com/project", dir)
		Expect(err).To(HaveOccurred())
		Expect(os.WriteFile(path, []byte(content), 0644)).To(Succeed())
		dtoDir := filepath.Join(root, "services", "demo", "dto")
		Expect(os.RemoveAll(dtoDir)).To(Succeed())
		Expect(os.WriteFile(dtoDir, []byte("file"), 0644)).To(Succeed())
		_, _, err = helpers.Discover(root, "example.com/project", dir)
		Expect(err).To(HaveOccurred())
	})
	It("ignores unrelated destination declarations and test source", func() {
		source := "// explanatory comment\n// @Mapper impl\ntype Mapper interface{\n// @Mapping Name=input\nMap(input string) dto.Record }"
		root, dir := mapperEdgeFixture(source, "const x=1\ntype Other struct{}\nfunc Helper(){}\ntype Record struct{Name string}")
		fixture.Write(root, "services/demo/dto/a_test.go", "invalid source")
		_, found, err := helpers.Discover(root, "example.com/project", dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeTrue())
	})
})
