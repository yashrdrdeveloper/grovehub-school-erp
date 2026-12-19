package grpchelpers_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestGRPCGatewayHelpers(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Edge Gateway gRPC Helpers Suite")
}
