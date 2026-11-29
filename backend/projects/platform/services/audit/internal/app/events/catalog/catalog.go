// Package catalog defines the immutable event registration boundary.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	coreevents "grovehub/libs/core/events"
	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/entity"
	validator "grovehub/services/audit/internal/app/validators/events"
	"grovehub/services/audit/internal/app/validators/events/constants"
)

type Projector func(context.Context, []byte) (entity.Activity, error)

type Registration struct {
	Type string
	Topic string
	Project Projector
}

type Catalog struct {
	byType map[string]Registration
	byTopic map[string]string
}

var eventType = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*\.v[1-9][0-9]*$`)
var topicName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,127}$`)

func New(registrations ...Registration) (*Catalog, error) {
	if len(registrations) == 0 {
		return nil, errors.New("audit event registrations required")
	}
	c := &Catalog{
		byType: make(map[string]Registration, len(registrations)),
		byTopic: make(map[string]string, len(registrations)),
	}
	for _, registration := range registrations {
		if len(registration.Type) > 128 || !eventType.MatchString(registration.Type) ||
			!topicName.MatchString(registration.Topic) || registration.Project == nil {
			return nil, errors.New("invalid audit event registration")
		}
		if _, ok := c.byType[registration.Type]; ok {
			return nil, errors.New("duplicate audit event type")
		}
		if _, ok := c.byTopic[registration.Topic]; ok {
			return nil, errors.New("duplicate audit topic")
		}
		c.byType[registration.Type] = registration
		c.byTopic[registration.Topic] = registration.Type
	}
	return c, nil
}

func (c *Catalog) Topics() map[string]string {
	result := make(map[string]string)
	if c != nil {
		for topic, kind := range c.byTopic {
			result[topic] = kind
		}
	}
	return result
}

func (c *Catalog) Topic(kind string) (string, bool) {
	if c == nil {
		return "", false
	}
	registration, ok := c.byType[kind]
	return registration.Topic, ok
}

func (c *Catalog) Kind(topic string) (string, bool) {
	if c == nil {
		return "", false
	}
	kind, ok := c.byTopic[topic]
	return kind, ok
}

// Project validates the common envelope independently of the registered
// schema-specific projector. The projector remains responsible for redaction,
// semantic identity and operation-specific constraints.
func (c *Catalog) Project(ctx context.Context, kind string, raw []byte) (entity.Activity, error) {
	if ctx == nil || c == nil {
		return entity.Activity{}, validator.ErrInvalidEvent
	}
	if err := ctx.Err(); err != nil {
		return entity.Activity{}, err
	}
	registration, ok := c.byType[kind]
	if !ok {
		return entity.Activity{}, validator.ErrInvalidEvent
	}

	var envelope coreevents.Envelope[json.RawMessage]
	if len(raw) > constants.MaxPayloadBytes || json.Unmarshal(raw, &envelope) != nil ||
		envelope.EventType != kind || envelope.Version != constants.EnvelopeVersion ||
		utils.ValidateUUID(envelope.ProjectID) != nil || utils.ValidateUUID(envelope.EventID) != nil || utils.ValidateUUID(envelope.AggregateID) != nil ||
		envelope.OccurredAt.IsZero() {
		return entity.Activity{}, validator.ErrInvalidEvent
	}

	value, err := registration.Project(ctx, raw)
	if err != nil {
		return entity.Activity{}, err
	}
	if err := ctx.Err(); err != nil {
		return entity.Activity{}, err
	}
	if value.ProjectID != envelope.ProjectID || value.SourceEventID != envelope.EventID || value.AssetID != envelope.AggregateID ||
		value.AuditType != kind || !value.OccurredAt.Equal(envelope.OccurredAt) ||
		utils.ValidateUUID(value.AuditID) != nil || value.TenantID == "" ||
		strings.TrimSpace(value.TenantID) != value.TenantID || len(value.TenantID) > 128 ||
		value.Source == "" || value.AssetType == "" || value.Operation == "" {
		return entity.Activity{}, validator.ErrInvalidEvent
	}
	return value, nil
}
