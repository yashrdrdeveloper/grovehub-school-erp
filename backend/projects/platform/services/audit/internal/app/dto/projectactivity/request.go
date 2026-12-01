package projectactivity

import "time"

// ActorID is an assertion by the authenticated publishing workload, not an
// independently authenticated user or a delegated session.
type Input struct {
	// @NotBlank
	EventID       string    `json:"eventId" validate:"notblank"`
	// @NotBlank
	ActorID       string    `json:"actorId" validate:"notblank"`
	// @NotBlank
	ResourceID    string    `json:"resourceId" validate:"notblank"`
	// @NotBlank
	Operation     string    `json:"operation" validate:"notblank"`
	OccurredAt    time.Time `json:"occurredAt"`
	CorrelationID *string   `json:"correlationId,omitempty"`
}

type SearchInput struct {
	PageNumber int `json:"pageNumber"`
	RowSize    int `json:"rowSize"`
}
