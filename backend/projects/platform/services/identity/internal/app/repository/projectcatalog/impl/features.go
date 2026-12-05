package impl

import (
	"gorm.io/gorm"

	coreid "grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	"grovehub/services/identity/internal/app/repository/projectcatalog/constants"
)

func registerFeatures(db *gorm.DB, projectID string, entries []projectcatalog.Feature) (int, error) {
	created := 0
	for _, entry := range entries {
		id, err := coreid.NewUUIDv7()
		if err != nil {
			return 0, err
		}
		insert := db.Exec(constants.InsertFeature, id, entry.Code, entry.Module, entry.Name, projectID)
		if insert.Error != nil {
			return 0, insert.Error
		}
		var stored definition
		found := db.Raw(constants.FindFeature, entry.Code, projectID).Scan(&stored)
		if found.Error != nil {
			return 0, found.Error
		}
		if utils.IsNotEqual(found.RowsAffected, 1) || utils.IsEmpty(stored.ID) || utils.IsNotEqual(stored.Module, entry.Module) || utils.IsNotEqual(stored.Name, entry.Name) {
			return 0, projectcatalog.ErrConflict
		}
		created += int(insert.RowsAffected)
	}
	return created, nil
}
