package receipt

import (
	"time"

	"grovehub/libs/core/request"
)

type Params struct {
	ProjectID string `path:"projectId"`
	TenantID  string `path:"tenantId"`
}

type GetParams struct {
	ProjectID string `path:"projectId"`
	TenantID string `path:"tenantId"`
	ExecutionID string `path:"executionId"`
}

type Input struct {
	ExecutionID     string    `json:"executionId"`
	ResourceType    string    `json:"resourceType"`
	ResourceID      string    `json:"resourceId"`
	Operation       string    `json:"operation"`
	PreviousVersion int64     `json:"previousVersion"`
	CorrelationID   *string   `json:"correlationId,omitempty"`
	OccurredAt      time.Time `json:"occurredAt"`
}

type Response struct {
	Input
	ProjectID  string `json:"projectId"`
	TenantID   string `json:"tenantId"`
	WorkloadID string `json:"workloadId"`
}

type WriteRequest struct {
	request.Request
	Params Params
	RequestBody Input
}

type GetRequest struct {
	request.Request
	Params GetParams
}
