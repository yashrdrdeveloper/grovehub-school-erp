package impl

import (
	"gorm.io/gorm"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
)

func registerPermissions(db *gorm.DB, projectID string, entries []projectcatalog.Permission) (int, error) {
	created := 0
	for _, entry := range entries {
		var feature definition
		found := db.Raw(constants.FindFeature, entry.FeatureCode, projectID).Scan(&feature)
		if found.Error != nil {
			return 0, found.Error
		}
		if utils.IsNotEqual(found.RowsAffected, 1) || utils.IsEmpty(feature.ID) || utils.IsNotEqual(feature.Module, entry.Module) {
			return 0, projectcatalog.ErrConflict
		}
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return 0, err
		}
		insert := db.Exec(constants.InsertPermission, id, entry.Code, entry.Module, entry.Name, feature.ID, projectID)
		if insert.Error != nil {
			return 0, insert.Error
		}
		var stored definition
		found = db.Raw(constants.FindPermission, entry.Code, projectID).Scan(&stored)
		if found.Error != nil {
			return 0, found.Error
		}
		if utils.IsNotEqual(found.RowsAffected, 1) || utils.IsEmpty(stored.ID) || utils.IsNotEqual(stored.Module, entry.Module) ||
			utils.IsNotEqual(stored.Name, entry.Name) || utils.IsNotEqual(stored.FeatureID, feature.ID) {
			return 0, projectcatalog.ErrConflict
		}
		created += int(insert.RowsAffected)
	}
	return created, nil
}
