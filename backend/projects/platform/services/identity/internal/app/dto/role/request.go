package role

import authconstants "grovehub/services/identity/internal/app/constants/authorization"

// CreateDraft intentionally excludes tenant, actor, status and permission grants.
type CreateDraft struct {
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	Personas    []authconstants.PersonaCode `json:"personas"`
}

// UpdateMetadata replaces the complete metadata set at the expected version.
type UpdateMetadata struct {
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	Personas    []authconstants.PersonaCode `json:"personas"`
	Version     int64                       `json:"version"`
}

type PreviewPermissions struct {
	Version int64                          `json:"version"`
	Codes   []authconstants.PermissionCode `json:"permissionCodes"`
}
