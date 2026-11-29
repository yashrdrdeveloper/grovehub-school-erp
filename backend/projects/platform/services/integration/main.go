// Package integration exposes the service bootstrap and explicit client capabilities.
package integration

import (
	"gorm.io/gorm"
	"grovehub/services/integration/internal/app/bootstrap"
	bootstrapimpl "grovehub/services/integration/internal/app/bootstrap/impl"
	"net/http"
	"grovehub/services/identity/client/invitation"
	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/client/mailreconciliation"
)

type Module = bootstrap.Runtime
type Dependencies = bootstrap.Dependencies
type Service = bootstrap.Service

// Bootstrap is the common typed service entry point.
func Bootstrap() Service {
	return bootstrapimpl.NewServiceBootstrap()
}

type DevAuth = bootstrap.DevAuth

func NewMailReconciliationClient(db *gorm.DB, jobs invitation.DeliveryReader) mail.Client {
	return bootstrapimpl.NewMailReconciliationClient(db, jobs)
}

func RegisterMailReconciliationHTTP(mux *http.ServeMux, client mail.Client) {
	bootstrapimpl.RegisterMailReconciliationHTTP(mux, client)
}

// NewMailReconciliationHTTPClient requires an authenticated workload handler.
func NewMailReconciliationHTTPClient(handler http.Handler) mailreconciliation.Client {
	return bootstrapimpl.NewMailReconciliationHTTPClient(handler)
}
