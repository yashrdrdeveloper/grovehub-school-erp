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
	ProjectID string `json:"projectId"`
	TenantID string `json:"tenantId"`
	WorkloadID string `json:"workloadId"`
	ExecutionID string `json:"executionId"`
	ResourceType string `json:"resourceType"`
	ResourceID string `json:"resourceId"`
	Operation string `json:"operation"`
	PreviousVersion string `json:"previousVersion"`
	CorrelationID *string `json:"correlationId,omitempty"`
	OccurredAt time.Time `json:"occurredAt"`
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

type SearchInput struct {
	PageNumber   int    `json:"pageNumber"`
	RowSize      int    `json:"rowSize"`
	ResourceType string `json:"resourceType,omitempty"`
	ResourceID   string `json:"resourceId,omitempty"`
	Operation    string `json:"operation,omitempty"`
}

type SearchRequest struct {
	request.Request
	Params Params
	RequestBody SearchInput
}

type SearchPage struct {
	Records    []Response `json:"records"`
	PageNumber int        `json:"pageNumber"`
	RowSize    int        `json:"rowSize"`
	HasMore    bool       `json:"hasMore"`
}
