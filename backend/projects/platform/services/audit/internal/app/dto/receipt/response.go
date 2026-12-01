package receipt

import "time"

type Response struct {
	ProjectID       string    `json:"projectId"`
	TenantID        string    `json:"tenantId"`
	WorkloadID      string    `json:"workloadId"`
	ExecutionID     string    `json:"executionId"`
	ResourceType    string    `json:"resourceType"`
	ResourceID      string    `json:"resourceId"`
	Operation       string    `json:"operation"`
	PreviousVersion string    `json:"previousVersion"`
	CorrelationID   *string   `json:"correlationId,omitempty"`
	OccurredAt      time.Time `json:"occurredAt"`
}

type SearchPage struct {
	Records    []Response `json:"records"`
	PageNumber int        `json:"pageNumber"`
	RowSize    int        `json:"rowSize"`
	HasMore    bool       `json:"hasMore"`
}
