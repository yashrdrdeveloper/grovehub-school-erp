package impl

import (
	"context"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/approval"
	approvalmapper "grovehub/services/identity/internal/app/mappers/approval"
	repo "grovehub/services/identity/internal/app/repository/approval"
	"grovehub/services/identity/internal/app/repository/authority"
	authrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/approval"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/count"
	countimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/count/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/detail"
	detailimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/detail/impl"
	"grovehub/services/identity/internal/app/services/approval/operations/read/internal/search"
	searchimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/search/impl"
	visibilityimpl "grovehub/services/identity/internal/app/services/approval/operations/read/internal/visibility/impl"
	"grovehub/services/identity/internal/app/services/authorization"
)

// @Service
type Operation struct {
	detail detail.Operation
	search search.Operation
	count  count.Operation
}

var _ approval.Reader = (*Operation)(nil)

func New(reader repo.Reader, repository repo.Repository, locker authority.Locker, snapshots authrepo.Repository, mapper approvalmapper.Mapper) approval.Reader {
	runner := visibilityimpl.New(repository, locker, snapshots)
	return &Operation{
		detail: detailimpl.New(reader, runner, mapper),
		search: searchimpl.New(reader, runner),
		count:  countimpl.New(reader, runner),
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
