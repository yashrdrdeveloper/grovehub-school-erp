package helpers

import (
	"gorm.io/gorm"

	"grovehub/libs/core/utils"
)

// ValidDatabase rejects an uninitialized GORM handle before repository wiring.
func ValidDatabase(db *gorm.DB) bool {
	return utils.IsNotNull(db) && utils.IsNotNull(db.Config) && utils.IsNotNull(db.Statement)
}
