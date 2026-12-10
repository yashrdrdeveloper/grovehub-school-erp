package postgres_test

import (
	"context"
	"errors"
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
)

var _ = Describe("transaction database ownership", func() {
	It("joins its own pool, rolls back atomically, and rejects a foreign pool", func() {
		firstDSN := os.Getenv("PROJECT_SCHOOL_TEST_DSN")
		secondDSN := os.Getenv("PROJECT_INTERNAL_TEST_DSN")
		if firstDSN == "" && secondDSN == "" {
			Skip("requires two isolated PostgreSQL project databases")
		}
		Expect(firstDSN).NotTo(BeEmpty())
		Expect(secondDSN).NotTo(BeEmpty())

		first, err := coredatabase.NewDB(firstDSN)
		Expect(err).NotTo(HaveOccurred())
		firstSQL, err := first.DB()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(firstSQL.Close)

		second, err := coredatabase.NewDB(secondDSN)
		Expect(err).NotTo(HaveOccurred())
		secondSQL, err := second.DB()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(secondSQL.Close)

		Expect(first.Connection(func(connection *gorm.DB) error {
			if err := connection.Exec("CREATE TEMP TABLE core_transaction_ownership_test (id integer PRIMARY KEY)").Error; err != nil {
				return err
			}
			ctx := context.Background()
			if err := coredatabase.RunTransaction(ctx, connection, func(tx context.Context) error {
				if err := coredatabase.TransactionDB(tx, connection).Exec("INSERT INTO core_transaction_ownership_test(id) VALUES (1)").Error; err != nil {
					return err
				}
				return coredatabase.RunTransaction(tx, connection, func(nested context.Context) error {
					return coredatabase.TransactionDB(nested, connection).Exec("INSERT INTO core_transaction_ownership_test(id) VALUES (2)").Error
				})
			}); err != nil {
				return err
			}

			rollback := errors.New("rollback owner transaction")
			err := coredatabase.RunTransaction(ctx, connection, func(tx context.Context) error {
				if err := coredatabase.TransactionDB(tx, connection).Exec("INSERT INTO core_transaction_ownership_test(id) VALUES (3)").Error; err != nil {
					return err
				}
				return rollback
			})
			Expect(errors.Is(err, rollback)).To(BeTrue())

			err = coredatabase.RunTransaction(ctx, connection, func(tx context.Context) error {
				return coredatabase.RunTransaction(tx, second, func(context.Context) error { return nil })
			})
			Expect(errors.Is(err, coredatabase.ErrForeignTransaction)).To(BeTrue())

			err = coredatabase.RunTransaction(ctx, connection, func(tx context.Context) error {
				return coredatabase.TransactionDB(tx, second).Exec("INSERT INTO core_transaction_ownership_test(id) VALUES (4)").Error
			})
			Expect(errors.Is(err, coredatabase.ErrForeignTransaction)).To(BeTrue())

			var count int64
			if err := connection.Raw("SELECT count(*) FROM core_transaction_ownership_test").Scan(&count).Error; err != nil {
				return err
			}
			Expect(count).To(Equal(int64(2)))
			return nil
		})).To(Succeed())
	})
})
