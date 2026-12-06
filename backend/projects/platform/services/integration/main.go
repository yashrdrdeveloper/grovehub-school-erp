// Package integration exposes the typed runtime bootstrap and Integration-owned
// client contracts. Reconciliation remains temporary until Communication exists.
package integration

import (
	"net/http"

	servicebootstrap "grovehub/services/integration/bootstrap"
	"grovehub/services/integration/client/mailreconciliation"
	internalbootstrap "grovehub/services/integration/internal/app/bootstrap"
	httpclient "grovehub/services/integration/internal/app/client/mailreconciliation/impl"
)

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }

type Dependencies = internalbootstrap.Dependencies

type DevAuth = internalbootstrap.DevAuth

func NewMailReconciliationHTTPClient(handler http.Handler) mailreconciliation.Client {
	return httpclient.New(handler)
}
