package impl_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	contract "grovehub/services/foundation/internal/app/bootstrap"
	bootstrap "grovehub/services/foundation/internal/app/bootstrap/impl"
)

// @Testing suite=FoundationBootstrap
func Specs() {
	Describe("Foundation bootstrap preconditions", func() {
		It("refuses to construct without a database", func() {
			_, err := bootstrap.Build(context.Background(), contract.Dependencies{})
			Expect(err).To(MatchError("foundation bootstrap requires a database"))
		})
		It("refuses to construct without a durable event store", func() {
			_, err := bootstrap.Build(context.Background(), contract.Dependencies{DB: &gorm.DB{}})
			Expect(err).To(MatchError("foundation bootstrap requires an event store"))
		})
	})
}
