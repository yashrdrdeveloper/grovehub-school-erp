// Package capability exposes the provider-owned Registry capability catalog API.
package capability

import (
	internal "grovehub/services/registry/internal/app/client/capability"
	implementation "grovehub/services/registry/internal/app/client/capability/impl"
	dto "grovehub/services/registry/internal/app/dto/capability"
)

type (
	Definition       = dto.Definition
	RegisterInput    = dto.RegisterInput
	RegisterRequest  = dto.RegisterRequest
	RegisterResponse = dto.RegisterResponse
)

// Client registers capability definitions for the authenticated provider workload.
// Registration never grants a capability to a workload.
type Client = internal.Client

var New = implementation.NewCapabilityClient
