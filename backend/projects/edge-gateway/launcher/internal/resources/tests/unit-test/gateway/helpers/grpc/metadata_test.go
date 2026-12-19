package grpchelpers_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"google.golang.org/grpc/metadata"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/gateway/helpers/grpc"
)

var _ = Describe("gRPC metadata forwarding", func() {
	It("keeps shared and custom metadata while dropping unrelated values", func() {
		incoming := metadata.Pairs(
			"authorization", "Bearer token",
			"x-gh-meta-tenant", "tenant-1",
			"x-untrusted", "drop-me",
		)
		ctx := metadata.NewIncomingContext(context.Background(), incoming)
		outgoingContext, err := grpchelpers.ForwardMetadata(ctx)
		Expect(err).NotTo(HaveOccurred())
		outgoing, ok := metadata.FromOutgoingContext(outgoingContext)
		Expect(ok).To(BeTrue())
		Expect(outgoing.Get("authorization")).To(Equal([]string{"Bearer token"}))
		Expect(outgoing.Get("x-gh-meta-tenant")).To(Equal([]string{"tenant-1"}))
		Expect(outgoing.Get("x-untrusted")).To(BeEmpty())
	})

	It("rejects custom metadata that exceeds the shared limit", func() {
		pairs := make([]string, 0, 2*17)
		for index := 0; index <= 16; index++ {
			pairs = append(pairs, "x-gh-meta-"+string(rune('a'+index)), "value")
		}
		ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(pairs...))
		_, err := grpchelpers.ForwardMetadata(ctx)
		Expect(err).To(HaveOccurred())
	})
})
