package provision

import rbacprovision "grovehub/services/identity/internal/app/services/rbacprovision"

// Operation reuses the service's stable typed provisioning contract.
type Operation = rbacprovision.Repository
