package accessors_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	sourceFixture "grovehub/libs/core/annotation/internal/resources/tests/helpers"
	"grovehub/libs/core/annotation/internal/src/generators/accessors"
)

var _ = Describe("Accessor generator", func() {
	It("discovers nested resource Accessors under a client boundary", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		sourceFixture.Write(root, "go.mod", "module grovehub\n")
		sourceFixture.Write(root, "services/integration/client/tenant/tenant.go", `package tenant
import "context"
type Tenant struct{}
type Client interface { Get(context.Context, string) (Tenant, error) }
`)
		sourceFixture.Write(owner, "internal/app/accessor/integration/tenant/tenant.go", `package tenant
import (
    "context"
    "grovehub/services/integration/client/tenant"
)
// @Accessor tenantAccessor
type Accessor interface {
    // @RequestConsumer client.Get
    Get(ctx context.Context, id string) (tenant.Tenant, error)
}
`)
		sourceFixture.Write(owner, "internal/app/accessor/integration/tenant/impl/tenant.go", `package impl
import "grovehub/services/integration/client/tenant"
type tenantAccessor struct { client tenant.Client }
`)
		Expect(accessors.GenerateAll(root)).To(Succeed())
		generated := filepath.Join(owner, ".generated/internal/app/accessor/integration/tenant/impl/zz_accessors.gen.go")
		Expect(sourceFixture.Read(generated)).To(ContainSubstring("return a.client.Get(ctx, id)"))
		compileGeneratedAccessor(GinkgoT(), root, "identity", "integration/tenant")
	})

	It("generates forwarding from the annotated dependency field", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		sourceFixture.Write(root, "go.mod", "module grovehub\n")
		sourceFixture.Write(root, "services/foundation/client/person/person.go", `package person
import "context"
type GetPersonByGIDRequest struct{}
type Person struct{}
type Client interface { GetPersonByGID(context.Context, GetPersonByGIDRequest) (Person, error) }
`)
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
		compileGeneratedAccessor(GinkgoT(), root, "identity", "foundation")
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
		sourceFixture.Write(root, "services/foundation/client/person/person.go", `package person
import "context"
type Client interface { Lookup(context.Context, ...string) bool }
`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/foundation.go", `package foundation
import "context"
// @Accessor foundationAccessor
type Accessor interface {
    // @RequestConsumer person.Lookup
    Lookup(ctx context.Context, values ...string) bool
}`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", "package impl\nimport person \"grovehub/services/foundation/client/person\"\ntype foundationAccessor struct { person person.Client }\n")
		Expect(accessors.GenerateAll(root)).To(Succeed())
		generated := sourceFixture.Read(filepath.Join(owner, ".generated/internal/app/accessor/foundation/impl/zz_accessors.gen.go"))
		Expect(generated).To(ContainSubstring("values ...string"))
		Expect(generated).To(ContainSubstring("return a.person.Lookup(ctx, values...)"))
		compileGeneratedAccessor(GinkgoT(), root, "identity", "foundation")
	})
	It("generates annotated forwarding while retaining manually composed capabilities", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		sourceFixture.Write(root, "go.mod", "module grovehub\n")
		sourceFixture.Write(root, "services/foundation/client/person/person.go", `package person
import "context"
type Request struct{}
type Result struct{}
type Client interface { Lookup(context.Context, Request) (Result, error) }
`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/foundation.go", `package foundation
import (
    "context"
    person "grovehub/services/foundation/client/person"
)
// @Accessor foundationAccessor
type Accessor interface {
    // @RequestConsumer client.Lookup
    Lookup(ctx context.Context, request person.Request) (person.Result, error)
    AccessVerifier() interface{}
}`)
		sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", `package impl
import (
    accessor "grovehub/services/identity/internal/app/accessor/foundation"
    person "grovehub/services/foundation/client/person"
)
type foundationAccessor struct { client person.Client }
var _ accessor.Accessor = (*foundationAccessor)(nil)
func (*foundationAccessor) AccessVerifier() interface{} { return nil }
`)
		Expect(accessors.GenerateAll(root)).To(Succeed())
		generated := sourceFixture.Read(filepath.Join(owner, ".generated/internal/app/accessor/foundation/impl/zz_accessors.gen.go"))
		Expect(generated).To(ContainSubstring("Lookup(ctx context.Context, request person.Request)"))
		Expect(generated).NotTo(ContainSubstring("func (a *foundationAccessor) AccessVerifier"))
		compileGeneratedAccessor(GinkgoT(), root, "identity", "foundation")
	})
	It("removes generated Accessor implementations for deleted resources", func() {
		root := GinkgoT().TempDir()
		owner := filepath.Join(root, "services", "identity")
		stale := sourceFixture.Write(owner, ".generated/internal/app/accessor/deleted/impl/zz_accessors.gen.go", "package impl")
		Expect(accessors.GenerateAll(root)).To(Succeed())
		_, err := os.Stat(stale)
		Expect(os.IsNotExist(err)).To(BeTrue())
	})
	It("rejects missing targets, incompatible signatures, and missing context propagation", func() {
		for _, test := range []struct {
			name, binding, accessor, target, expected string
		}{
			{name: "missing target", binding: "person.Missing", accessor: "Lookup(ctx context.Context, value string) error", target: "Lookup(context.Context, string) error", expected: "target method does not exist"},
			{name: "argument mismatch", binding: "person.Lookup", accessor: "Lookup(ctx context.Context, value string) error", target: "Lookup(context.Context, int) error", expected: "parameter 2 is not assignable"},
			{name: "return mismatch", binding: "person.Lookup", accessor: "Lookup(ctx context.Context, value string) error", target: "Lookup(context.Context, string) bool", expected: "target return 1 is not assignable"},
			{name: "missing context", binding: "person.Lookup", accessor: "Lookup(value string) error", target: "Lookup(string) error", expected: "first parameter must be context.Context"},
			{name: "variadic mismatch", binding: "person.Lookup", accessor: "Lookup(ctx context.Context, values ...string) error", target: "Lookup(context.Context, []string) error", expected: "variadic parameter declarations do not match"},
			{name: "return count mismatch", binding: "person.Lookup", accessor: "Lookup(ctx context.Context, value string)", target: "Lookup(context.Context, string) error", expected: "return count mismatch"},
		} {
			By(test.name)
			root := GinkgoT().TempDir()
			owner := filepath.Join(root, "services", "identity")
			sourceFixture.Write(root, "go.mod", "module grovehub\n")
			sourceFixture.Write(root, "services/foundation/client/person/person.go", "package person\nimport \"context\"\ntype Client interface { "+test.target+" }\n")
			accessorSource := "package foundation\n"
			if strings.Contains(test.accessor, "context.Context") {
				accessorSource += "import \"context\"\n"
			}
			accessorSource += "// @Accessor generatedAccessor\ntype Accessor interface {\n// @RequestConsumer " + test.binding + "\n" + test.accessor + "\n}"
			sourceFixture.Write(owner, "internal/app/accessor/foundation/foundation.go", accessorSource)
			sourceFixture.Write(owner, "internal/app/accessor/foundation/impl/foundation.go", "package impl\nimport person \"grovehub/services/foundation/client/person\"\ntype generatedAccessor struct { person person.Client }\n")
			Expect(accessors.GenerateAll(root)).To(MatchError(ContainSubstring(test.expected)))
		}
	})
})

func compileGeneratedAccessor(t GinkgoTInterface, root, service, resource string) {
	t.Helper()
	owner := filepath.Join(root, "services", service)
	generated := filepath.Join(owner, ".generated", "internal", "app", "accessor", resource, "impl", "zz_accessors.gen.go")
	logical := filepath.Join(owner, "internal", "app", "accessor", resource, "impl", "zz_accessors.gen.go")
	overlayPath := filepath.Join(root, ".generated", "overlay.json")
	if err := os.MkdirAll(filepath.Dir(overlayPath), 0700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(struct {
		Replace map[string]string `json:"Replace"`
	}{Replace: map[string]string{logical: generated}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overlayPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "test", "-overlay="+overlayPath, "./services/"+service+"/internal/app/accessor/"+resource+"/impl")
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Accessor package did not compile: %v\n%s", err, output)
	}
}
