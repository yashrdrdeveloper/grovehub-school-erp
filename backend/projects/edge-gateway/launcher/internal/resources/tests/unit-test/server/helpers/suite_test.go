package helpers_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestServerHelpers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Edge Gateway Server Helpers Suite")
}
