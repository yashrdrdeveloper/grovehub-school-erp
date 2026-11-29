package projectactivity

import (
	"time"

	"grovehub/libs/core/request"
)

type Params struct {
	ProjectID string `path:"projectId"`
}

// ActorID is an assertion by the authenticated publishing workload, not an
// independently authenticated user or a delegated session.
type Input struct {
	EventID string `json:"eventId"`
	ActorID string `json:"actorId"`
	ResourceID string `json:"resourceId"`
	Operation string `json:"operation"`
	OccurredAt time.Time `json:"occurredAt"`
	CorrelationID *string `json:"correlationId,omitempty"`
}

type Response struct {
	Input
	ProjectID string `json:"projectId"`
	WorkloadID string `json:"workloadId"`
}

type SearchInput struct {
	PageNumber int `json:"pageNumber"`
	RowSize int `json:"rowSize"`
}

type SearchPage struct {
	Records []Response `json:"records"`
	PageNumber int `json:"pageNumber"`
	RowSize int `json:"rowSize"`
	HasMore bool `json:"hasMore"`
}

type WriteRequest struct {
	request.Request
	Params Params
	RequestBody Input
}

type SearchRequest struct {
	request.Request
	Params Params
	RequestBody SearchInput
}
