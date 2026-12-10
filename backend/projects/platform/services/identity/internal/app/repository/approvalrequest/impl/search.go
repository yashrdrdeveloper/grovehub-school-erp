package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/repository/approvalrequest"
	queries "grovehub/services/identity/internal/app/repository/approvalrequest/constants/query"
	searchconfig "grovehub/services/identity/internal/app/repository/approvalrequest/helpers/search"
	searchhelpers "grovehub/services/identity/internal/app/repository/helpers/search"
)

func (reader *Reader) Search(ctx context.Context, visibility approval.Visibility, query coresearch.Query[string]) (coresearch.QueryResult[dto.Summary], error) {
	db, err := reader.scoped(ctx, visibility)
	if err != nil {
		return coresearch.QueryResult[dto.Summary]{}, err
	}
	var total *int64
	if query.PageNumber == 0 {
		count, err := searchhelpers.CursorTotal(db, query, searchconfig.Config, queries.CountProjection, nil)
		if err != nil {
			return coresearch.QueryResult[dto.Summary]{}, err
		}
		total = &count
	}
	rows, err := coresearch.Execute[string, dto.Summary](db.Select(queries.SummaryProjection), query, searchconfig.Config)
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
