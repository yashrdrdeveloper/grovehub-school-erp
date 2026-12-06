// Package integration exposes the typed runtime bootstrap and Integration-owned
// client contracts. Reconciliation remains temporary until Communication exists.
package integration

import (
	"net/http"

	"gorm.io/gorm"

	servicebootstrap "grovehub/services/integration/bootstrap"
	"grovehub/services/integration/client/mail"
	"grovehub/services/integration/client/mailreconciliation"
	internalbootstrap "grovehub/services/integration/internal/app/bootstrap"
	clientimpl "grovehub/services/integration/internal/app/client/mail/impl"
	httpclient "grovehub/services/integration/internal/app/client/mailreconciliation/impl"
	mailservice "grovehub/services/integration/internal/app/services/mail/impl"
)

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }

type Dependencies = internalbootstrap.Dependencies

type DevAuth = internalbootstrap.DevAuth

// NewMailReconciliationClient is a temporary caller for the Communication-service TODO.
func NewMailReconciliationClient(db *gorm.DB, jobs mail.JobReader) mail.Client {
	return clientimpl.NewMailClient(mailservice.New(db, jobs))
}

func NewMailReconciliationHTTPClient(handler http.Handler) mailreconciliation.Client {
	return httpclient.New(handler)
}
