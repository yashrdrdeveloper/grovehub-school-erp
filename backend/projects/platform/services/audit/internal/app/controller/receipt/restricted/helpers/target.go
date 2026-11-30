package helpers

import "grovehub/libs/platform/scope"

func Target(projectID, tenantID string) scope.Target {
	return scope.Target{Level: scope.Tenant, ProjectID: projectID, TenantID: tenantID}
}
