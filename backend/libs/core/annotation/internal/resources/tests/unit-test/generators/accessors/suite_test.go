package accessors_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAccessorGenerator(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Accessor Generator Suite")
}
