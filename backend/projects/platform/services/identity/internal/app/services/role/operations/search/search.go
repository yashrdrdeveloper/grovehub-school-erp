package search

import (
	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	roledto "grovehub/services/identity/internal/app/dto/role"
	rolemapper "grovehub/services/identity/internal/app/mappers/role"
	rolerepo "grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/role/operations/search/helpers"
)

// Hydrate maps role rows with the composed mapper and builds pagination metadata.
func Hydrate(query coresearch.Query[string], rows coresearch.QueryResult[rolerepo.Detail], mapper rolemapper.Mapper) (coresearch.Result[roledto.Detail], error) {
	if utils.IsNull(mapper) {
		return coresearch.Result[roledto.Detail]{}, authorization.ErrUnavailable
	}
	result := coresearch.Result[roledto.Detail]{Items: make([]roledto.Detail, 0, len(rows.Items)), PageInfo: coresearch.NewPageResponse(query, rows)}
	for _, detail := range rows.Items {
		result.Items = append(result.Items, mapper.ToDetail(detail))
	}
	if !rows.HasNext || utils.IsEmpty(rows.Items) {
		return result, nil
	}
	cursor, err := helpers.EncodeNextCursor(query, rows.Items[len(rows.Items)-1].Role)
	if err != nil {
		return coresearch.Result[roledto.Detail]{}, err
	}
	result.PageInfo.NextCursor = cursor
	return result, nil
}
