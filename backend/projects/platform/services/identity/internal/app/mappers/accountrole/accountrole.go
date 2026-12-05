package accountrole

import (
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
)

// @Mapper Mapper
type Mapper interface {
	// @Mapping AccountID=assignment.AccountID
	// @Mapping Status=assignment.Status
	// @Mapping Version=assignment.Version
	// @Mapping PrimaryRoleID=assignment.PrimaryRoleID
	// @Mapping SecondaryRoleIDs=assignment.SecondaryRoleIDs
	ToAssignment(assignment repo.Assignment) dto.Assignment
}
