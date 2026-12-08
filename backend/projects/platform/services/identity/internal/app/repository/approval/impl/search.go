package impl

import (
	"context"

	"gorm.io/gorm"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/approval/constants"
	searchconfig "grovehub/services/identity/internal/app/repository/approval/helpers/search"
	queryconstants "grovehub/services/identity/internal/app/repository/constants/query"
)

func (reader *Reader) Search(ctx context.Context, visibility approval.Visibility, query coresearch.Query[string]) (coresearch.QueryResult[dto.Summary], error) {
	db, err := reader.scoped(ctx, visibility)
	if err != nil {
		return coresearch.QueryResult[dto.Summary]{}, err
	}
	var total *int64
	if query.PageNumber == 0 {
		countQuery := query
		countQuery.Cursor = nil
		countQuery.Offset = 0
		countDB, err := coresearch.Apply(db.Session(&gorm.Session{}), countQuery, searchconfig.Config)
		if err != nil {
			return coresearch.QueryResult[dto.Summary]{}, err
		}
		var count int64
		if err := countDB.Select(constants.CountProjection).Limit(queryconstants.GORMUnpaginatedValue).Offset(queryconstants.GORMUnpaginatedValue).Count(&count).Error; err != nil {
			return coresearch.QueryResult[dto.Summary]{}, err
		}
		total = &count
	}
	rows, err := coresearch.Execute[string, dto.Summary](db.Select(constants.SummaryProjection), query, searchconfig.Config)
	if err == nil && utils.IsNotNull(total) {
		rows.TotalRecords = total
	}
	return rows, err
}

func (reader *Reader) CountInbox(ctx context.Context, visibility approval.Visibility) (int64, error) {
	visibility.Inbox = true
	db, err := reader.scoped(ctx, visibility)
	if err != nil {
		return 0, err
	}
	var count int64
	err = db.Count(&count).Error
	return count, err
}
