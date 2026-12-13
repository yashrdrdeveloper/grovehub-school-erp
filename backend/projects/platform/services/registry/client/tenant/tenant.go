package tenant

import (
	internal "grovehub/services/registry/internal/app/client/tenant"
	implementation "grovehub/services/registry/internal/app/client/tenant/impl"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/tenant"
)

type (
	GetRequest    = dto.GetRequest
	CreateRequest = dto.CreateRequest
	StatusRequest = dto.StatusRequest
	Params        = dto.Params
	ProjectParams = dto.ProjectParams
	CreateInput   = dto.CreateInput
	StatusInput   = dto.StatusInput
	Response      = dto.Response
	Status        = status.Status
)

const (
	Active   = status.Active
	Disabled = status.Disabled
)

// Client preserves the restricted HTTP authorization and validation boundary.
type Client = internal.Client

var New = implementation.NewTenantClient
