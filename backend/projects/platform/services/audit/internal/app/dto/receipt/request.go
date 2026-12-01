package receipt

import "time"

type Input struct {
	// @NotBlank
	ExecutionID     string    `json:"executionId" validate:"notblank"`
	// @NotBlank
	ResourceType    string    `json:"resourceType" validate:"notblank"`
	// @NotBlank
	ResourceID      string    `json:"resourceId" validate:"notblank"`
	// @NotBlank
	Operation       string    `json:"operation" validate:"notblank"`
	PreviousVersion int64     `json:"previousVersion"`
	CorrelationID   *string   `json:"correlationId,omitempty"`
	OccurredAt      time.Time `json:"occurredAt"`
}

type SearchInput struct {
	PageNumber   int    `json:"pageNumber"`
	RowSize      int    `json:"rowSize"`
	ResourceType string `json:"resourceType,omitempty"`
	ResourceID   string `json:"resourceId,omitempty"`
	Operation    string `json:"operation,omitempty"`
}
