package impl

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
)

func activate(db *gorm.DB, update, read, projectID, code string) (int, error) {
	result := db.Exec(update, projectID, code)
	if result.Error != nil {
		return 0, result.Error
	}
	if _, err := activeID(db, read, projectID, code); err != nil {
		return 0, err
	}
	return int(result.RowsAffected), nil
}

func activeID(db *gorm.DB, query, projectID, code string) (string, error) {
	var id string
	result := db.Raw(query, projectID, code).Scan(&id)
	if result.Error != nil {
		return "", result.Error
	}
	if utils.IsNotEqual(result.RowsAffected, 1) || utils.IsEmpty(id) {
		return "", projectcatalog.ErrConflict
	}
	return id, nil
}
