package impl

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	projectcontroller "grovehub/services/audit/internal/app/controller/projectactivity/restricted/impl"
	receiptcontroller "grovehub/services/audit/internal/app/controller/receipt/restricted/impl"
	projectrepo "grovehub/services/audit/internal/app/repository/projectactivity/impl"
	receiptqueries "grovehub/services/audit/internal/app/repository/receipt/constants"
	receiptrepo "grovehub/services/audit/internal/app/repository/receipt/impl"
	schemaqueries "grovehub/services/audit/internal/app/repository/schema/constants"
	"grovehub/services/audit/internal/app/routes"
	projectservice "grovehub/services/audit/internal/app/services/projectactivity/impl"
	receiptservice "grovehub/services/audit/internal/app/services/receipt/impl"
	"grovehub/services/registry/client/authorization"
)

// RegisterScopedHTTP mounts independently authorized project activity and receipt routes.
// The audit database must already be migrated; runtime never creates tables.
func RegisterScopedHTTP(mux *http.ServeMux, db *gorm.DB, verifier authorization.Verifier) error {
	if mux == nil || db == nil || db.Config == nil || db.Statement == nil || verifier == nil {
		return errors.New("scoped audit dependencies required")
	}
	if err := db.Exec(receiptqueries.Check).Error; err != nil {
		return err
	}
	if err := db.Exec(schemaqueries.ProjectActivityQuery).Error; err != nil {
		return err
	}
	routes.RegisterScopedReceiptHTTP(mux, receiptcontroller.New(receiptservice.New(receiptrepo.New(db)), verifier))
	routes.RegisterProjectActivityHTTP(mux, projectcontroller.New(projectservice.New(projectrepo.New(db)), verifier))
	return nil
}
