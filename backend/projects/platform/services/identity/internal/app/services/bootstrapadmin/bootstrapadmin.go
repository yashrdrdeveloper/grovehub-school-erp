package bootstrapadmin

import "grovehub/services/identity/internal/app/services/bootstrapadmin/operations/provision"

// Service is the operator-only first administrator provisioning contract.
type Service interface {
	provision.Operation
}
