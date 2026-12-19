// Package dto exposes Registry tenant wire contracts without the in-process client implementation.
package dto

import (
	status "grovehub/services/registry/internal/app/constants/domain"
	internal "grovehub/services/registry/internal/app/dto/tenant"
)

type (
	GetRequest    = internal.GetRequest
	CreateRequest = internal.CreateRequest
	StatusRequest = internal.StatusRequest
	Params        = internal.Params
	ProjectParams = internal.ProjectParams
	CreateInput   = internal.CreateInput
	StatusInput   = internal.StatusInput
	Response      = internal.Response
	Status        = status.Status
)

const (
	Active   = status.Active
	Disabled = status.Disabled
)
