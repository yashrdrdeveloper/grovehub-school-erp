package impl_test

import (
	"context"
	"errors"

	"github.com/DATA-DOG/go-sqlmock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"grovehub/launcher/internal/src/bootstrap/impl"
)

func mockPool() (*gorm.DB, sqlmock.Sqlmock) {
	raw, expect, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	Expect(err).NotTo(HaveOccurred())
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: raw}), &gorm.Config{DisableAutomaticPing: true})
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = raw.Close() })
	return db, expect
}

// @Testing suite=LauncherBootstrapImplementation
func DatabaseSpecs() {
	Describe("PostgreSQL pool ownership", func() {
		It("rejects missing DSN, bad pool limits, failed GORM open, and a missing underlying SQL pool", func() {
			t := GinkgoT()
			ctx := context.Background()
			t.Setenv("DATABASE_URL", "")
			t.Setenv("PLATFORM_DB_MAX_OPEN", "")
			t.Setenv("PLATFORM_DB_MAX_IDLE", "")
			pools := impl.NewPostgresPools(func(string) (*gorm.DB, error) {
				Fail("unexpected opener")
				return nil, nil
			})
			_, err := pools.Business(ctx)
			Expect(err).To(MatchError(impl.ErrDatabaseURLRequired))
			t.Setenv("DATABASE_URL", "fixture")
			t.Setenv("PLATFORM_DB_MAX_OPEN", "0")
			_, err = pools.Business(ctx)
			Expect(err).To(HaveOccurred())
			t.Setenv("PLATFORM_DB_MAX_OPEN", "")
			pools = impl.NewPostgresPools(func(string) (*gorm.DB, error) {
				return nil, errors.New("open failed")
			})
			_, err = pools.Business(ctx)
			Expect(err).To(MatchError(ContainSubstring("create postgres gorm db")))
			pools = impl.NewPostgresPools(func(string) (*gorm.DB, error) {
				return &gorm.DB{Config: &gorm.Config{}}, nil
			})
			_, err = pools.Business(ctx)
			Expect(err).To(MatchError(ContainSubstring("access postgres sql db")))
		})
		It("configures a healthy business pool and closes it after an unsuccessful health check", func() {
			t := GinkgoT()
			t.Setenv("DATABASE_URL", " fixture ")
			t.Setenv("PLATFORM_DB_MAX_OPEN", "7")
			t.Setenv("PLATFORM_DB_MAX_IDLE", "3")
			ctx := context.Background()
			db, expect := mockPool()
			expect.ExpectPing()
			pools := impl.NewPostgresPools(func(dsn string) (*gorm.DB, error) {
				Expect(dsn).To(Equal("fixture"))
				return db, nil
			})
			got, err := pools.Business(ctx)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(BeIdenticalTo(db))
			raw, err := got.DB()
			Expect(err).NotTo(HaveOccurred())
			Expect(raw.Stats().MaxOpenConnections).To(Equal(7))
			Expect(expect.ExpectationsWereMet()).To(Succeed())
			failed, failedExpect := mockPool()
			failedExpect.ExpectPing().WillReturnError(errors.New("database offline"))
			failedExpect.ExpectClose()
			pools = impl.NewPostgresPools(func(string) (*gorm.DB, error) {
				return failed, nil
			})
			_, err = pools.Business(ctx)
			Expect(err).To(MatchError(ContainSubstring("ping postgres gorm db")))
			Expect(failedExpect.ExpectationsWereMet()).To(Succeed())
		})
		It("reuses the business pool unless an Audit database URL is configured", func() {
			t := GinkgoT()
			t.Setenv("DATABASE_URL", "business")
			t.Setenv("AUDIT_DATABASE_URL", "")
			t.Setenv("PLATFORM_DB_MAX_OPEN", "")
			t.Setenv("PLATFORM_DB_MAX_IDLE", "")
			t.Setenv("AUDIT_DB_MAX_OPEN", "")
			t.Setenv("AUDIT_DB_MAX_IDLE", "")
			ctx := context.Background()
			shared, sharedExpect := mockPool()
			pools := impl.NewPostgresPools(func(string) (*gorm.DB, error) {
				Fail("unexpected opener for the shared business pool")
				return nil, nil
			})
			got, release, err := pools.Audit(ctx, shared)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(BeIdenticalTo(shared))
			Expect(release).NotTo(BeNil())
			release()
			sharedExpect.ExpectPing()
			raw, err := got.DB()
			Expect(err).NotTo(HaveOccurred())
			Expect(raw.Ping()).To(Succeed())
			Expect(sharedExpect.ExpectationsWereMet()).To(Succeed())

			t.Setenv("AUDIT_DATABASE_URL", "audit")
			db, expect := mockPool()
			expect.ExpectPing()
			expect.ExpectClose()
			pools = impl.NewPostgresPools(func(dsn string) (*gorm.DB, error) {
				Expect(dsn).To(Equal("audit"))
				return db, nil
			})
			got, closePool, err := pools.Audit(ctx, shared)
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(BeIdenticalTo(db))
			Expect(got).NotTo(BeIdenticalTo(shared))
			raw, err = got.DB()
			Expect(err).NotTo(HaveOccurred())
			Expect(raw.Stats().MaxOpenConnections).To(Equal(5))
			closePool()
			Expect(expect.ExpectationsWereMet()).To(Succeed())

			pools = impl.NewPostgresPools(func(string) (*gorm.DB, error) {
				return nil, errors.New("database unavailable")
			})
			got, closePool, err = pools.Audit(ctx, nil)
			Expect(got).To(BeNil())
			Expect(closePool).To(BeNil())
			Expect(err).To(MatchError("could not open Audit PostgreSQL database"))
		})
		It("opens only the named service runtime role and rejects an administrative or foreign login", func() {
			t := GinkgoT()
			ctx := context.Background()
			t.Setenv("FOUNDATION_DB_MAX_OPEN", "4")
			t.Setenv("FOUNDATION_DB_MAX_IDLE", "2")
			db, expect := mockPool()
			expect.ExpectPing()
			expect.ExpectQuery("SELECT current_user").WillReturnRows(sqlmock.NewRows([]string{"current_user"}).AddRow("grovehub_foundation_runtime"))
			pools := impl.NewPostgresPools(func(dsn string) (*gorm.DB, error) {
				Expect(dsn).To(Equal("foundation-role-dsn"))
				return db, nil
			})
			got, _, err := pools.Service(ctx, "foundation", "foundation-role-dsn")
			Expect(err).NotTo(HaveOccurred())
			Expect(got).To(BeIdenticalTo(db))
			raw, err := got.DB()
			Expect(err).NotTo(HaveOccurred())
			Expect(raw.Stats().MaxOpenConnections).To(Equal(4))
			Expect(expect.ExpectationsWereMet()).To(Succeed())

			wrong, wrongExpect := mockPool()
			wrongExpect.ExpectPing()
			wrongExpect.ExpectQuery("SELECT current_user").WillReturnRows(sqlmock.NewRows([]string{"current_user"}).AddRow("rbac_test"))
			wrongExpect.ExpectClose()
			pools = impl.NewPostgresPools(func(string) (*gorm.DB, error) { return wrong, nil })
			got, _, err = pools.Service(ctx, "foundation", "admin-dsn")
			Expect(got).To(BeNil())
			Expect(err).To(MatchError(ContainSubstring(impl.ErrUnexpectedServiceDatabaseRole.Error())))
			Expect(wrongExpect.ExpectationsWereMet()).To(Succeed())
		})
	})
}
