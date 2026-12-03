package role

import (
	roledto "grovehub/services/identity/internal/app/dto/role"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
)

// @Mapper Mapper
type Mapper interface {
	// @Mapping RoleID=detail.Role.RoleID
	// @Mapping Name=detail.Role.Name
	// @Mapping Description=detail.Role.Description
	// @Mapping Status=string(detail.Role.Status)
	// @Mapping Personas=copyPersonas(detail.Personas)
	// @Mapping Version=detail.Role.Version
	// @Mapping CreatedAt=detail.Role.CreatedAt
	// @Mapping UpdatedAt=detail.Role.UpdatedAt
	ToDetail(detail rolerepo.Detail) roledto.Detail
}
