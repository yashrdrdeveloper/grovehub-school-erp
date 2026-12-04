package impl

import (
	"gorm.io/gorm"

	"grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/repository/accountrole/constants"
)

func replaceAssignments(db *gorm.DB, request accountrole.Replacement) error {
	if err := db.Exec(constants.DeleteAssignments, request.TenantID, request.AccountID).Error; err != nil {
		return err
	}
	if err := db.Exec(constants.InsertAssignment, request.TenantID, request.AccountID, request.PrimaryRoleID, constants.PrimaryAssignment, request.ActorID).Error; err != nil {
		return err
	}
	for _, id := range request.SecondaryRoleIDs {
		if err := db.Exec(constants.InsertAssignment, request.TenantID, request.AccountID, id, constants.SecondaryAssignment, request.ActorID).Error; err != nil {
			return err
		}
	}
	result := db.Exec(constants.AdvanceAccountVersion, request.TenantID, request.AccountID, request.Version)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return accountrole.ErrVersionConflict
	}
	return nil
}
