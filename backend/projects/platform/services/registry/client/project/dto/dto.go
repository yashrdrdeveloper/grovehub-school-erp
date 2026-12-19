// Package dto exposes Registry project wire contracts without the in-process client implementation.
package dto

import (
	status "grovehub/services/registry/internal/app/constants/domain"
	internal "grovehub/services/registry/internal/app/dto/project"
)

type (
	GetRequest    = internal.GetRequest
	CreateRequest = internal.CreateRequest
	StatusRequest = internal.StatusRequest
	Params        = internal.Params
	CreateInput   = internal.CreateInput
	StatusInput   = internal.StatusInput
	Response      = internal.Response
	Status        = status.Status
)

const (
	Active   = status.Active
	Disabled = status.Disabled
)
