package accessors_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	sourceFixture "grovehub/libs/core/annotation/internal/resources/tests/helpers"
	"grovehub/libs/core/annotation/internal/src/generators/accessors"
)

var _ = Describe("Accessor generator", func() {
	It("generates forwarding from the annotated dependency field", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		sourceFixture.Write(root, "go.mod", "module grovehub\n")
		sourceFixture.Write(owner, "internal/app/accessor/foundation/foundation.go", `package foundation
import (
    "context"
    person "grovehub/services/foundation/client/person"
)
type Person = person.Person
type GetPersonByGIDRequest = person.GetPersonByGIDRequest
// @Accessor foundationAccessor
type Accessor interface {
    // @RequestConsumer person.GetPersonByGID
    GetPersonByGID(ctx context.Context, request GetPersonByGIDRequest) (Person, error)
}`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", `package impl
import person "grovehub/services/foundation/client/person"
type foundationAccessor struct { person person.Client }
`)
		Expect(accessors.GenerateAll(root)).To(Succeed())
		generated := filepath.Join(owner, ".generated/internal/app/accessor/foundation/impl/zz_accessors.gen.go")
		contents := sourceFixture.Read(generated)
		Expect(contents).To(ContainSubstring("func (a *foundationAccessor) GetPersonByGID"))
		Expect(contents).To(ContainSubstring("accessor \"grovehub/services/identity/internal/app/accessor/foundation\""))
		Expect(contents).To(ContainSubstring("accessor.GetPersonByGIDRequest"))
		Expect(contents).To(ContainSubstring("return a.person.GetPersonByGID(ctx, request)"))
	})
	It("rejects an annotated target without a matching implementation dependency", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		sourceFixture.Write(root, "go.mod", "module grovehub\n")
		sourceFixture.Write(owner, "internal/app/accessor/foundation/foundation.go", `package foundation
import (
    "context"
    person "grovehub/services/foundation/client/person"
)
// @Accessor foundationAccessor
type Accessor interface {
    // @RequestConsumer person.GetPersonByGID
    GetPersonByGID(ctx context.Context, request person.GetPersonByGIDRequest) (person.Person, error)
}`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", `package impl
type foundationAccessor struct { other any }
`)
		Expect(accessors.GenerateAll(root)).To(MatchError(ContainSubstring(`no dependency field "person"`)))
	})
	It("expands variadic arguments and returns single non-error results", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		sourceFixture.Write(root, "go.mod", "module grovehub\n")
		sourceFixture.Write(owner, "internal/app/accessor/foundation/foundation.go", "package foundation\n// @Accessor foundationAccessor\ntype Accessor interface {\n// @RequestConsumer person.Lookup\nLookup(values ...string) bool\n}")
		sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", "package impl\ntype foundationAccessor struct { person any }\n")
		Expect(accessors.GenerateAll(root)).To(Succeed())
		generated := sourceFixture.Read(filepath.Join(owner, ".generated/internal/app/accessor/foundation/impl/zz_accessors.gen.go"))
		Expect(generated).To(ContainSubstring("values ...string"))
		Expect(generated).To(ContainSubstring("return a.person.Lookup(values...)"))
	})
	It("removes generated Accessor implementations for deleted resources", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		stale := sourceFixture.Write(owner, ".generated/internal/app/accessor/deleted/impl/zz_accessors.gen.go", "package impl")
		Expect(accessors.GenerateAll(root)).To(Succeed())
		_, err := os.Stat(stale)
		Expect(os.IsNotExist(err)).To(BeTrue())
	})
})
