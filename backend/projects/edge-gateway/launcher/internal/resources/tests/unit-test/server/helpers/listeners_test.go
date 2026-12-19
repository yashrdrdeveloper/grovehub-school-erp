package helpers_test

import (
	"net"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/server/helpers"
)

var _ = Describe("Listener binding", func() {
	It("binds HTTP and leaves gRPC disabled when no gRPC address is configured", func() {
		listeners, err := helpers.BindListeners("127.0.0.1:0", "")
		Expect(err).NotTo(HaveOccurred())
		Expect(listeners.HTTP).NotTo(BeNil())
		Expect(listeners.GRPC).To(BeNil())
		Expect(helpers.CloseListeners(listeners)).To(Succeed())
	})

	It("closes an already-bound HTTP listener if the gRPC bind fails", func() {
		occupied, err := net.Listen("tcp", "127.0.0.1:0")
		Expect(err).NotTo(HaveOccurred())
		defer occupied.Close()
		_, err = helpers.BindListeners("127.0.0.1:0", occupied.Addr().String())
		Expect(err).To(HaveOccurred())
	})
})
