// Package events exposes transport-independent event envelopes and execution rules.
package events

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"grovehub/libs/core/events/internal/src/contracts"
	"grovehub/libs/core/events/internal/src/operations/causation"
	"grovehub/libs/core/events/internal/src/operations/correlation"
	"grovehub/libs/core/events/internal/src/operations/envelope"
	"grovehub/libs/core/events/internal/src/operations/pipeline"
)

// Event is a transport-neutral immutable pending event shared by service
// event stores and replay sources.
type Event struct {
	EventID  string
	Topic    string
	Payload  []byte
	Metadata map[string]string
}

// ReplaySource is the generic read-only view needed by operator replay tools.
type ReplaySource interface {
	Published(context.Context, string, string, string) (Event, error)
}

const (
	AuditActivityEventType = "audit.activity.occurred.v1"
	AuditActivityTopic     = "audit_activity"
	EventIDMetadata        = "event-id"
	EventTypeMetadata      = "event-type"
	ProjectIDMetadata      = "project-id"
	TenantIDMetadata       = "tenant-id"
	SourceMetadata         = "source"
	ScopeLevelMetadata     = "scope-level"
	CorrelationIDMetadata  = "correlation-id"
	CausationIDMetadata    = "causation-id"
)

var auditIdentityNamespace = uuid.MustParse("bca86488-355c-4c40-a2cf-41121835ed83")

// AuditActivity is generic audit metadata and a producer-sanitized data projection.
// Business services own whether and how their payload is safe to publish.
type AuditActivity struct {
	OccurrenceID     string          `json:"occurrenceId"`
	TenantID         string          `json:"tenantId"`
	Source           string          `json:"source"`
	AssetType        string          `json:"assetType"`
	AssetID          string          `json:"assetId"`
	ActorID          string          `json:"actorId,omitempty"`
	PersonID         string          `json:"personId,omitempty"`
	SubjectAccountID string          `json:"subjectAccountId,omitempty"`
	AssetVersion     int64           `json:"assetVersion,omitempty"`
	Operation        string          `json:"operation"`
	OccurredAt       time.Time       `json:"occurredAt"`
	Data             json.RawMessage `json:"data,omitempty"`
}

// VersionedAuditEventID returns the stable logical event identifier used for
// a versioned resource change. Keep this contract independent of the publisher.
func VersionedAuditEventID(projectID string, data AuditActivity) string {
	key, _ := json.Marshal([]any{
		"versioned-source", projectID, data.TenantID, data.Source, data.AssetType,
		data.AssetID, data.Operation, data.AssetVersion,
	})
	return uuid.NewSHA1(auditIdentityNamespace, key).String()
}

// OccurrenceAuditEventID returns a stable ID for non-versioned activities.
func OccurrenceAuditEventID(projectID string, data AuditActivity, correlationID string) string {
	key, _ := json.Marshal([]any{
		"occurrence-source", projectID, data.TenantID, data.Source, data.AssetType,
		data.AssetID, data.Operation, data.OccurredAt.UTC(), correlationID,
	})
	return uuid.NewSHA1(auditIdentityNamespace, key).String()
}

// Envelope is the public event wire contract.
type Envelope[T any] = contracts.Envelope[T]

// Metadata carries event identity and schema metadata.
type Metadata = contracts.Metadata

// Rules composes eligibility, construction and delivery using a consumer-owned message.
type Rules[T any, M any] = contracts.Rules[T, M]

// ErrIncompleteRules indicates that a required pipeline callback is missing.
var ErrIncompleteRules = contracts.ErrIncompleteRules

// WithCorrelationID explicitly propagates the workflow/request correlation ID.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return correlation.WithID(ctx, id)
}

// WithCausationID records the originating command or triggering event ID.
func WithCausationID(ctx context.Context, id string) context.Context {
	return causation.WithID(ctx, id)
}

// NewEnvelope builds a versioned event. Explicit metadata overrides context IDs.
func NewEnvelope[T any](ctx context.Context, metadata Metadata, data T) Envelope[T] {
	return envelope.New(ctx, metadata, data)
}

// Run executes event eligibility, construction and enqueue in order.
func Run[T any, M any](ctx context.Context, value T, rules Rules[T, M]) error {
	return pipeline.Run(ctx, value, rules)
}
