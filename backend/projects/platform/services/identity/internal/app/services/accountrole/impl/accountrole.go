package impl

import (
	"context"

	"grovehub/libs/core/utils"
	dto "grovehub/services/identity/internal/app/dto/accountrole"
	repo "grovehub/services/identity/internal/app/repository/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole"
	"grovehub/services/identity/internal/app/services/accountrole/operations/get"
	getimpl "grovehub/services/identity/internal/app/services/accountrole/operations/get/impl"
	"grovehub/services/identity/internal/app/services/accountrole/operations/preview"
	previewimpl "grovehub/services/identity/internal/app/services/accountrole/operations/preview/impl"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/security/principal"
)

// @Service
type Service struct {
	get     get.Operation
	preview preview.Operation
}

var _ accountrole.Service = (*Service)(nil)

func New(repository repo.Repository, authorizer authorization.Service) accountrole.Service {
	return &Service{
		get:     getimpl.New(repository, authorizer),
		preview: previewimpl.New(repository, authorizer),
	}
}

func (service *Service) Get(ctx context.Context, accountID string) (repo.Assignment, error) {
	if utils.IsNull(ctx) {
		return repo.Assignment{}, principal.ErrAuthenticationRequired
	}
	if utils.IsNull(service) || utils.IsNull(service.get) {
		return repo.Assignment{}, authorization.ErrUnavailable
	}
	return service.get.Execute(ctx, accountID)
}

func (service *Service) Preview(ctx context.Context, accountID string, request dto.Replace) (dto.Preview, error) {
	if utils.IsNull(ctx) {
		return dto.Preview{}, principal.ErrAuthenticationRequired
	}
	if utils.IsNull(service) || utils.IsNull(service.preview) {
		return dto.Preview{}, authorization.ErrUnavailable
	}
	return service.preview.Execute(ctx, accountID, request)
}
