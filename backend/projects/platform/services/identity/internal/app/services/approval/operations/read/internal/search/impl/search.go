package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	repo "grovehub/services/identity/internal/app/repository/approvalrequest"
	"grovehub/services/identity/internal/app/services/approval/helpers"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/search"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/visibility"
	"grovehub/services/identity/internal/app/services/authorization"
	validator "grovehub/services/identity/internal/app/validators/approval"
)

type Operation struct {
	reader     repo.Reader
	visibility visibility.Runner
	validator  validator.Validator
}

var _ search.Operation = (*Operation)(nil)

func New(reader repo.Reader, runner visibility.Runner, validation validator.Validator) search.Operation {
	return &Operation{reader: reader, visibility: runner, validator: validation}
}

func (operation *Operation) Execute(ctx context.Context, request coresearch.Request, inbox bool) (coresearch.Result[dto.Summary], error) {
	if utils.IsNull(operation) || utils.IsNull(operation.validator) {
		return coresearch.Result[dto.Summary]{}, authorization.ErrUnavailable
	}
	query, err := operation.validator.NormalizeSearch(request)
	if err != nil {
		return coresearch.Result[dto.Summary]{}, err
	}
	if utils.IsNull(operation) || utils.IsNull(operation.reader) || utils.IsNull(operation.visibility) {
		return coresearch.Result[dto.Summary]{}, authorization.ErrUnavailable
	}

	var result coresearch.Result[dto.Summary]
	err = operation.visibility.Run(ctx, func(tx context.Context, scope repo.Visibility) error {
		scope.Inbox = inbox
		rows, err := operation.reader.Search(tx, scope, query)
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
