package capability

import (
	"grovehub/libs/core/request"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type EmptyRequest struct {
	request.Request
}

type Discovery struct {
	Permissions                       []authconstants.PermissionCode `json:"permissions"`
	Actions                           map[string]bool                `json:"actions"`
	ExecutionConfigured               bool                           `json:"executionConfigured"`
	ExecutionRequiresReauthentication bool                           `json:"executionRequiresReauthentication"`
}

type Permission struct {
	Code        authconstants.PermissionCode `json:"code"`
	Name        string                       `json:"name"`
	Feature     authconstants.FeatureCode    `json:"feature"`
	CanDelegate bool                         `json:"canDelegate"`
}

type Catalog struct {
	Permissions []Permission `json:"permissions"`
}
