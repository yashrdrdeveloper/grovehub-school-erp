package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	dto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	validator "grovehub/services/identity/internal/app/validators/approval"
)

func (service *ReadService) History(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Summary], error) {
	return service.search(ctx, request, false)
}

func (service *ReadService) Inbox(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Summary], error) {
	return service.search(ctx, request, true)
}

func (service *ReadService) search(ctx context.Context, request coresearch.Request, inbox bool) (coresearch.Result[dto.Summary], error) {
	query, err := validator.NormalizeSearch(request)
	if err != nil {
		return coresearch.Result[dto.Summary]{}, err
	}
	var result coresearch.Result[dto.Summary]
	err = service.read(ctx, func(tx context.Context, scope repo.Visibility) error {
		scope.Inbox = inbox
		rows, err := service.reader.Search(tx, scope, query)
		if err != nil {
			return err
		}
		result, err = helpers.Hydrate(query, rows)
		return err
	})
	if err != nil {
		return coresearch.Result[dto.Summary]{}, err
	}
	return result, nil
}
