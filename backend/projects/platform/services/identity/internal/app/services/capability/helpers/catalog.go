package helpers

import (
	"slices"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	dto "grovehub/services/identity/internal/app/dto/capability"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	repo "grovehub/services/identity/internal/app/services/capability/readmodel"
)

func Catalog(rows []repo.Entry, effective []authconstants.PermissionCode) dto.Catalog {
	result := dto.Catalog{Permissions: make([]dto.Permission, 0, len(rows))}
	canManage := slices.Contains(effective, authconstants.RolePermissionManage)
	for _, row := range rows {
		// Available has already scoped registered rows to the tenant's live project.
		if !authhelpers.MatchesTenantRegistration(row.Code, row.Feature, row.ProjectID, row.ProjectID) {
			continue
		}
		name := row.Name
		if definition, known := authhelpers.FindPermission(row.Code); known {
			name = definition.Name
		}
		if utils.IsEmpty(name) {
			continue
		}
		result.Permissions = append(result.Permissions, dto.Permission{Code: row.Code, Name: name, Feature: row.Feature, CanDelegate: canManage && slices.Contains(effective, row.Code)})
	}
	return result
}
