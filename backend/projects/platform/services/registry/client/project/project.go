package project

import (
	internal "grovehub/services/registry/internal/app/client/project"
	implementation "grovehub/services/registry/internal/app/client/project/impl"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/project"
)

type (
	GetRequest    = dto.GetRequest
	CreateRequest = dto.CreateRequest
	StatusRequest = dto.StatusRequest
	Params        = dto.Params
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

var New = implementation.NewProjectClient
