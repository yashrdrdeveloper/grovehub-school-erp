package connection_test

import (
	"context"
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"grovehub/libs/core/database/internal/src/postgres/operations/connection"
)

var _ = Describe("NewDB", func() {
	It("rejects malformed PostgreSQL connection strings without a live database", func() {
		_, err := connection.NewDB("postgres://%zz")

		Expect(err).To(HaveOccurred())
	})

	It("requires and honors a caller context during connection verification", func() {
		_, err := connection.NewDBContext(nil, "postgres://user:pass@127.0.0.1:1/database?sslmode=disable")
		Expect(err).To(MatchError(context.Canceled))

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = connection.NewDBContext(ctx, "postgres://user:pass@127.0.0.1:1/database?sslmode=disable")
		Expect(errors.Is(err, context.Canceled)).To(BeTrue())
	})
})
