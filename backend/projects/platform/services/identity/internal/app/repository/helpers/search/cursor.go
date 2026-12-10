package search

import (
	"gorm.io/gorm"

	coresearch "grovehub/libs/core/search"
	queryconstants "grovehub/services/identity/internal/app/repository/constants/query"
)

// CursorTotal runs the resource-scoped, filtered count used by legacy
// cursor-only searches. model is set only when the resource requires GORM's
// model projection to preserve its existing count semantics.
func CursorTotal(db *gorm.DB, query coresearch.Query[string], config coresearch.Config, projection string, model any) (int64, error) {
	countQuery := query
	countQuery.Cursor = nil
	countQuery.Offset = 0
	countDB, err := coresearch.Apply(db.Session(&gorm.Session{}), countQuery, config)
	if err != nil {
		return 0, err
	}
	if model != nil {
		countDB = countDB.Model(model)
	}
	var total int64
	if err := countDB.Select(projection).
		Limit(queryconstants.GORMUnpaginatedValue).
		Offset(queryconstants.GORMUnpaginatedValue).
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}
