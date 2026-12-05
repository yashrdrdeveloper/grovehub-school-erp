package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/count"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/detail"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/search"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Operation struct {
	detail detail.Operation
	search search.Operation
	count  count.Operation
}

var _ approval.Reader = (*Operation)(nil)

func New(detailOperation detail.Operation, searchOperation search.Operation, countOperation count.Operation) approval.Reader {
	return &Operation{
		detail: detailOperation,
		search: searchOperation,
		count:  countOperation,
	}
}

func (service *Operation) Detail(ctx context.Context, requestID string) (dto.Detail, error) {
	if utils.IsNull(service) || utils.IsNull(service.detail) {
		return dto.Detail{}, authorization.ErrUnavailable
	}
	return service.detail.Execute(ctx, requestID)
}

func (service *Operation) History(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Summary], error) {
	if utils.IsNull(service) || utils.IsNull(service.search) {
		return coresearch.Result[dto.Summary]{}, authorization.ErrUnavailable
	}
	return service.search.Execute(ctx, request, false)
}

func (service *Operation) Inbox(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Summary], error) {
	if utils.IsNull(service) || utils.IsNull(service.search) {
		return coresearch.Result[dto.Summary]{}, authorization.ErrUnavailable
	}
	return service.search.Execute(ctx, request, true)
}

func (service *Operation) PendingCount(ctx context.Context) (int64, error) {
	if utils.IsNull(service) || utils.IsNull(service.count) {
		return 0, authorization.ErrUnavailable
	}
	return service.count.Execute(ctx)
}
