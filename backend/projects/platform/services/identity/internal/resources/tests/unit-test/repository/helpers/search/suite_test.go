package search_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRepositorySearchHelpers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Repository Search Helpers Suite")
}
