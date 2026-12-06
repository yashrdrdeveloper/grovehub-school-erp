// Package identity exposes the typed runtime bootstrap and owned identity clients.
package identity

import servicebootstrap "grovehub/services/identity/bootstrap"

func Bootstrap() servicebootstrap.Bootstrap { return servicebootstrap.New() }
