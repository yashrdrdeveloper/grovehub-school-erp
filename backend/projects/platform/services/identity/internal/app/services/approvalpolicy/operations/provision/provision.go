package provision

import approvalpolicy "grovehub/services/identity/internal/app/services/approvalpolicy"

// Operation reuses the service's stable offline provisioning contract.
type Operation = approvalpolicy.Provisioner
