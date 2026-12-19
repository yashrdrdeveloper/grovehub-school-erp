package helpers_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestBootstrapHelpers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Edge Gateway Bootstrap Helpers Suite")
}
