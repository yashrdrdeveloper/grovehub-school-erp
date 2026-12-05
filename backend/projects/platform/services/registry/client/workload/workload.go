package workload

import (
	"context"

	"grovehub/libs/core/request"
	status "grovehub/services/registry/internal/app/constants/domain"
	dto "grovehub/services/registry/internal/app/dto/workload"
)

type (
	GetRequest = dto.GetRequest
	CreateRequest = dto.CreateRequest
	StatusRequest = dto.StatusRequest
	KeyRequest = dto.KeyRequest
	RevokeKeyRequest = dto.RevokeKeyRequest
	GrantRequest = dto.GrantRequest
	RevokeGrantRequest = dto.RevokeGrantRequest
	Params = dto.Params
	KeyParams = dto.KeyParams
	GrantParams = dto.GrantParams
	CreateInput = dto.CreateInput
	StatusInput = dto.StatusInput
	KeyInput = dto.KeyInput
	GrantInput = dto.GrantInput
	Response = dto.Response
	GrantResponse = dto.GrantResponse
	Status = status.Status
	Empty = request.Empty
)

const (
	Active = status.Active
	Disabled = status.Disabled
)

// Client preserves the restricted HTTP authorization and validation boundary.
// @Client workloadClient
type Client interface {
	// @RequestLine GET /restricted/workloads/{workloadId}
	Get(ctx context.Context, input dto.GetRequest) (dto.Response, error)

	// @RequestLine POST /restricted/workloads
	Create(ctx context.Context, input dto.CreateRequest) (dto.Response, error)

	// @RequestLine PATCH /restricted/workloads/{workloadId}/status
	ChangeStatus(ctx context.Context, input dto.StatusRequest) (dto.Response, error)

	// @RequestLine POST /restricted/workloads/{workloadId}/keys
	RegisterKey(ctx context.Context, input dto.KeyRequest) (request.Empty, error)

	// @RequestLine DELETE /restricted/workloads/{workloadId}/keys/{keyId}
	RevokeKey(ctx context.Context, input dto.RevokeKeyRequest) (request.Empty, error)

	// @RequestLine POST /restricted/workloads/{workloadId}/grants
	CreateGrant(ctx context.Context, input dto.GrantRequest) (dto.GrantResponse, error)

	// @RequestLine DELETE /restricted/workloads/{workloadId}/grants/{grantId}
	RevokeGrant(ctx context.Context, input dto.RevokeGrantRequest) (request.Empty, error)
}
