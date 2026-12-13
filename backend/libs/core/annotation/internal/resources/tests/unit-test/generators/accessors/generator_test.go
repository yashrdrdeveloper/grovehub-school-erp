package accessors_test

import (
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
// @Accessor foundationAccessor
type Accessor interface {
    // @RequestConsumer person.GetPersonByGID
    GetPersonByGID(ctx context.Context, request person.GetPersonByGIDRequest) (person.Person, error)
}`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", `package impl
import person "grovehub/services/foundation/client/person"
type foundationAccessor struct { person person.Client }
`)
		Expect(accessors.GenerateAll(root)).To(Succeed())
		generated := filepath.Join(owner, ".generated/internal/app/accessor/foundation/impl/zz_accessors.gen.go")
		contents := sourceFixture.Read(generated)
		Expect(contents).To(ContainSubstring("func (a *foundationAccessor) GetPersonByGID"))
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
})
