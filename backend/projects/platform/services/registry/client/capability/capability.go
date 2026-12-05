// Package capability exposes the provider-owned Registry capability catalog API.
package capability

import (
	"context"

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
// @Client capabilityClient
type Client interface {
	// @RequestLine POST /restricted/capabilities
	Register(ctx context.Context, input dto.RegisterRequest) (dto.RegisterResponse, error)
}
