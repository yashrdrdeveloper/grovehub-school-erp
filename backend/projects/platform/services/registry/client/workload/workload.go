package workload

import (
	"grovehub/libs/core/request"
	internal "grovehub/services/registry/internal/app/client/workload"
	implementation "grovehub/services/registry/internal/app/client/workload/impl"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/workload"
)

type (
	GetRequest         = dto.GetRequest
	CreateRequest      = dto.CreateRequest
	StatusRequest      = dto.StatusRequest
	KeyRequest         = dto.KeyRequest
	RevokeKeyRequest   = dto.RevokeKeyRequest
	GrantRequest       = dto.GrantRequest
	RevokeGrantRequest = dto.RevokeGrantRequest
	Params             = dto.Params
	KeyParams          = dto.KeyParams
	GrantParams        = dto.GrantParams
	CreateInput        = dto.CreateInput
	StatusInput        = dto.StatusInput
	KeyInput           = dto.KeyInput
	GrantInput         = dto.GrantInput
	Response           = dto.Response
	GrantResponse      = dto.GrantResponse
	Status             = status.Status
	Empty              = request.Empty
)

const (
	Active   = status.Active
	Disabled = status.Disabled
)

// Client preserves the restricted HTTP authorization and validation boundary.
type Client = internal.Client

var New = implementation.NewWorkloadClient
