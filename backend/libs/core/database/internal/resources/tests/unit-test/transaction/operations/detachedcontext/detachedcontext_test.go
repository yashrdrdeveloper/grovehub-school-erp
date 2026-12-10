package detachedcontext_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"grovehub/libs/core/database/internal/src/transaction/helpers"
	"grovehub/libs/core/database/internal/src/transaction/operations/detachedcontext"
)

var _ = Describe("DetachedContext", func() {
	It("retains values, cancellation, deadline and removes transaction state", func() {
		type key struct{}
		deadline := time.Now().Add(time.Minute)
		parent, cancel := context.WithDeadline(context.WithValue(context.Background(), key{}, "trace"), deadline)
		child, _ := helpers.Bind(parent, nil, nil)
		detached := detachedcontext.DetachedContext(child)
		gotDeadline, ok := detached.Deadline()
		Expect(ok).To(BeTrue())
		Expect(gotDeadline).To(Equal(deadline))
		cancel()

		Expect(detached.Value(key{})).To(Equal("trace"))
		Expect(detached.Err()).To(Equal(context.Canceled))
		_, ok = helpers.FromContext(detached)
		Expect(ok).To(BeFalse())
	})

	It("retains the context value when no deadline or cancellation is set", func() {
		type key struct{}
		parent := context.WithValue(context.Background(), key{}, "trace")
		child, _ := helpers.Bind(parent, nil, nil)
		detached := detachedcontext.DetachedContext(child)

		Expect(detached.Value(key{})).To(Equal("trace"))
		Expect(detached.Err()).NotTo(HaveOccurred())
		_, ok := helpers.FromContext(detached)
		Expect(ok).To(BeFalse())
	})
})
