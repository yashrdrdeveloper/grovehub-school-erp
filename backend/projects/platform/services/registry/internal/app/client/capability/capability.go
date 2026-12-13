package capability

import (
	"context"

	dto "grovehub/services/registry/internal/app/dto/capability"
)

// @Client capabilityClient
type Client interface {
	// @RequestLine POST /restricted/capabilities
	Register(ctx context.Context, input dto.RegisterRequest) (dto.RegisterResponse, error)
}
