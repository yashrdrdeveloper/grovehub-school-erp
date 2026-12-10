package search_test

import (
	"errors"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	coresearch "grovehub/libs/core/search"
	databasemock "grovehub/libs/core/tests/mocks/database"
	searchhelpers "grovehub/services/identity/internal/app/repository/helpers/search"
)

var _ = Describe("CursorTotal", func() {
	It("rejects a cursor count whose sort field is not allowlisted", func() {
		db, mock, cleanup, err := databasemock.NewPostgres()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() {
			mock.ExpectClose()
			Expect(cleanup()).To(Succeed())
			Expect(mock.ExpectationsWereMet()).To(Succeed())
		})

		_, err = searchhelpers.CursorTotal(db.Table("records"), coresearch.Query[string]{
			Sort: coresearch.QuerySort{Field: "untrusted", Direction: coresearch.DirectionAscending},
		}, coresearch.Config{}, "COUNT(*)", nil)

		Expect(errors.Is(err, coresearch.ErrInvalidQuery)).To(BeTrue())
	})
})
