package helpers

import (
	"slices"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/permission"
	dto "grovehub/services/identity/internal/app/dto/capability"
	repo "grovehub/services/identity/internal/app/repository/capability"
)

func Catalog(rows []repo.Entry, effective []permission.Code) dto.Catalog {
	result := dto.Catalog{Permissions: make([]dto.Permission, 0, len(rows))}
	canManage := slices.Contains(effective, permission.RolePermissionManage)
	for _, row := range rows {
		// Available has already scoped registered rows to the tenant's live project.
		if !permission.MatchesTenantRegistration(row.Code, row.Feature, row.ProjectID, row.ProjectID) {
			continue
		}
		name := row.Name
		if definition, known := permission.Find(row.Code); known {
			name = definition.Name
		}
		if utils.IsEmpty(name) {
			continue
		}
		result.Permissions = append(result.Permissions, dto.Permission{Code: row.Code, Name: name, Feature: row.Feature, CanDelegate: canManage && slices.Contains(effective, row.Code)})
	}
	return result
}
