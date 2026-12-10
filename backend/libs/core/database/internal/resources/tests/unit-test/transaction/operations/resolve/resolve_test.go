package resolve_test

import (
	"context"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"grovehub/libs/core/database/internal/src/transaction/helpers"
	"grovehub/libs/core/database/internal/src/transaction/operations/resolve"
	databasemock "grovehub/libs/core/tests/mocks/database"
)

var _ = Describe("Database", func() {
	It("uses the bound database instead of the fallback when state exists", func() {
		db, mock, cleanup, err := databasemock.NewPostgres()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() {
			mock.ExpectClose()
			Expect(cleanup()).To(Succeed())
			Expect(mock.ExpectationsWereMet()).To(Succeed())
		})
		ctx := context.Background()
		child, _ := helpers.Bind(ctx, db, db)

		Expect(resolve.Database(child, db).Statement.Context).To(Equal(child))
		Expect(resolve.Database(ctx, db).Statement.Context).To(Equal(ctx))
	})

	It("rejects a context-bound transaction when the fallback belongs to another pool", func() {
		first, firstMock, firstCleanup, err := databasemock.NewPostgres()
		Expect(err).NotTo(HaveOccurred())
		second, secondMock, secondCleanup, err := databasemock.NewPostgres()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() {
			firstMock.ExpectClose()
			secondMock.ExpectClose()
			Expect(firstCleanup()).To(Succeed())
			Expect(secondCleanup()).To(Succeed())
			Expect(firstMock.ExpectationsWereMet()).To(Succeed())
			Expect(secondMock.ExpectationsWereMet()).To(Succeed())
		})
		ctx, _ := helpers.Bind(context.Background(), first, first)

		resolved := resolve.Database(ctx, second)
		Expect(resolved.Error).To(MatchError(resolve.ErrForeignTransaction))
	})
})
